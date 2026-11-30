package rag

import (
	"context"
	"crypto/md5"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/zeromicro/go-zero/core/logx"
)

// Pipeline RAG检索增强生成管线
// 完整流程：缓存检查 → Embedding → 向量检索 → 重排序 → 缓存写入
type Pipeline struct {
	embedder   *Embedder
	store      *QdrantStore
	cache      *Cache
	reranker   *Reranker
	searchTopK int
	rerankTopN int
}

// NewPipeline 创建RAG管线
func NewPipeline(embedder *Embedder, store *QdrantStore, cache *Cache, reranker *Reranker, topK, topN int) *Pipeline {
	if topK <= 0 {
		topK = 10
	}
	if topN <= 0 {
		topN = 3
	}
	return &Pipeline{
		embedder:   embedder,
		store:      store,
		cache:      cache,
		reranker:   reranker,
		searchTopK: topK,
		rerankTopN: topN,
	}
}

// QueryResult RAG查询结果
type QueryResult struct {
	Documents []Document `json:"documents"`  // 检索到的文档块
	FromCache bool       `json:"from_cache"` // 是否来自缓存
}

// Query 执行RAG检索
// 1. 检查Redis缓存
// 2. Query向量化
// 3. Qdrant余弦相似度检索 top_k=10
// 4. Cohere Rerank精准排序
// 5. 缓存结果
func (p *Pipeline) Query(ctx context.Context, query string) (*QueryResult, error) {
	// 1. 检查缓存
	if p.cache != nil {
		if docs, found, err := p.cache.Get(ctx, query); err == nil && found {
			logx.Infof("[RAG] 缓存命中: %q", query[:min(50, len(query))])
			return &QueryResult{Documents: docs, FromCache: true}, nil
		}
	}

	// 2. Query向量化
	queryVec, err := p.embedder.EmbedQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询向量化失败: %w", err)
	}

	// 3. 向量检索（余弦相似度，返回top_k候选）
	candidates, err := p.store.Search(ctx, queryVec, p.searchTopK, nil)
	if err != nil {
		return nil, fmt.Errorf("向量检索失败: %w", err)
	}

	if len(candidates) == 0 {
		return &QueryResult{Documents: nil, FromCache: false}, nil
	}

	// 4. Cohere Rerank重排序（精准排序后取top_n）
	reranked, err := p.reranker.Rerank(ctx, query, candidates)
	if err != nil {
		logx.Errorf("[RAG] Rerank失败，使用原始排序: %v", err)
		// 降级：使用原始排序结果
		if len(candidates) > p.rerankTopN {
			reranked = candidates[:p.rerankTopN]
		} else {
			reranked = candidates
		}
	}

	// 5. 缓存结果
	if p.cache != nil {
		if err := p.cache.Set(ctx, query, reranked); err != nil {
			logx.Errorf("[RAG] 缓存写入失败: %v", err)
		}
	}

	return &QueryResult{Documents: reranked, FromCache: false}, nil
}

// BuildRAGPrompt 基于检索结果构建RAG增强的系统提示
func BuildRAGPrompt(baseSystemPrompt string, docs []Document, userQuery string) string {
	if len(docs) == 0 {
		return baseSystemPrompt
	}

	var contextParts []string
	for i, doc := range docs {
		part := fmt.Sprintf("【参考知识%d】来源: %s", i+1, doc.Source)
		if doc.Question != "" {
			part += fmt.Sprintf("\n问题: %s", doc.Question)
		}
		part += fmt.Sprintf("\n内容:\n%s", doc.Content)
		contextParts = append(contextParts, part)
	}

	ragInstruction := `
【RAG知识库检索结果】
以下是从知识库中检索到的相关内容，请优先基于这些内容回答用户问题。
回答规则：
1. 优先使用知识库中的准确信息回答
2. 如果知识库内容不足以完整回答，可以补充你的知识，但要明确区分
3. 引用知识库内容时保持准确，不要篡改原始信息
4. 回答要简洁有条理，适当使用列表格式
`

	return baseSystemPrompt + ragInstruction + "\n" +
		strings.Join(contextParts, "\n\n") +
		"\n\n【用户问题】\n" + userQuery
}

// GenerateWithContext 使用检索上下文生成回答（非流式）
func (p *Pipeline) GenerateWithContext(
	ctx context.Context,
	chatModel model.ToolCallingChatModel,
	docs []Document,
	userQuery string,
	history []*schema.Message,
) (string, error) {
	systemPrompt := BuildRAGPrompt(ragSystemPrompt, docs, userQuery)

	messages := make([]*schema.Message, 0, len(history)+2)
	messages = append(messages, schema.SystemMessage(systemPrompt))
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(userQuery))

	resp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("LLM生成失败: %w", err)
	}

	return resp.Content, nil
}

// StreamWithContext 使用检索上下文流式生成回答
// 返回消息列表供调用方进行流式读取
func (p *Pipeline) StreamWithContext(
	ctx context.Context,
	chatModel model.ToolCallingChatModel,
	docs []Document,
	userQuery string,
	history []*schema.Message,
) ([]*schema.Message, error) {
	systemPrompt := BuildRAGPrompt(ragSystemPrompt, docs, userQuery)

	messages := make([]*schema.Message, 0, len(history)+2)
	messages = append(messages, schema.SystemMessage(systemPrompt))
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(userQuery))

	return messages, nil
}

const ragSystemPrompt = `你是天机学堂的AI助手"小天"，一个友好、专业的智能助教。

你的职责：
1. 基于知识库检索结果，准确回答用户关于平台、售后、课程等方面的问题
2. 帮助学员解答课程相关问题
3. 推荐合适的课程
4. 提供学习建议

回答规范：
- 使用简洁清晰的中文回答
- 优先使用知识库中的准确信息
- 如果不确定答案，诚实告知用户
- 保持友好、耐心的态度
- 回答要有条理，必要时使用列表或分点说明`

// md5Hash 生成MD5哈希（用于缓存key）
func md5Hash(text string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(text)))
}
