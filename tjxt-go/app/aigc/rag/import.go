package rag

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Importer 知识库文档导入器
type Importer struct {
	chunker  *Chunker
	embedder *Embedder
	store    *QdrantStore
}

// NewImporter 创建文档导入器
func NewImporter(chunker *Chunker, embedder *Embedder, store *QdrantStore) *Importer {
	return &Importer{
		chunker:  chunker,
		embedder: embedder,
		store:    store,
	}
}

// ImportResult 导入结果
type ImportResult struct {
	FilesProcessed int `json:"files_processed"`
	TotalChunks    int `json:"total_chunks"`
	TotalEmbedded  int `json:"total_embedded"`
	Errors         int `json:"errors"`
}

// ImportDir 导入目录下所有Markdown文件
func (imp *Importer) ImportDir(ctx context.Context, dir string) (*ImportResult, error) {
	// 确保集合存在
	exists, err := imp.store.CollectionExists(ctx)
	if err != nil {
		return nil, fmt.Errorf("检查集合失败: %w", err)
	}
	if !exists {
		logx.Infof("[RAG Import] 集合 %s 不存在，正在创建...", imp.store.collection)
		if err := imp.store.CreateCollection(ctx); err != nil {
			return nil, fmt.Errorf("创建集合失败: %w", err)
		}
		// 等待集合初始化
		time.Sleep(2 * time.Second)
	}

	// 扫描所有.md文件
	files, err := imp.scanMarkdownFiles(dir)
	if err != nil {
		return nil, fmt.Errorf("扫描文件失败: %w", err)
	}

	logx.Infof("[RAG Import] 发现 %d 个Markdown文件", len(files))

	result := &ImportResult{}

	for _, file := range files {
		logx.Infof("[RAG Import] 处理文件: %s", filepath.Base(file))

		// 1. 分块
		chunks, err := imp.chunker.ChunkMarkdown(file)
		if err != nil {
			logx.Errorf("[RAG Import] 分块失败 %s: %v", file, err)
			result.Errors++
			continue
		}
		result.FilesProcessed++
		result.TotalChunks += len(chunks)

		if len(chunks) == 0 {
			logx.Infof("[RAG Import] 文件无有效内容: %s", filepath.Base(file))
			continue
		}

		// 2. 批量Embedding
		texts := make([]string, len(chunks))
		for i, chunk := range chunks {
			texts[i] = chunk.Content
		}

		vectors, err := imp.embedder.EmbedTexts(ctx, texts)
		if err != nil {
			logx.Errorf("[RAG Import] Embedding失败 %s: %v", filepath.Base(file), err)
			result.Errors++
			continue
		}
		result.TotalEmbedded += len(vectors)

		// 3. 构建Qdrant点
		points := make([]qdrantPoint, len(chunks))
		for i, chunk := range chunks {
			points[i] = qdrantPoint{
				ID:      chunk.ID,
				Vector:  vectors[i],
				Payload: chunkPayload(chunk),
			}
		}

		// 4. 批量写入Qdrant
		if err := imp.store.AddPoints(ctx, points); err != nil {
			logx.Errorf("[RAG Import] 写入Qdrant失败 %s: %v", filepath.Base(file), err)
			result.Errors++
			continue
		}

		logx.Infof("[RAG Import] ✓ %s: %d个知识块已导入", filepath.Base(file), len(chunks))
	}

	logx.Infof("[RAG Import] 导入完成: %d个文件, %d个块, %d个向量, %d个错误",
		result.FilesProcessed, result.TotalChunks, result.TotalEmbedded, result.Errors)

	return result, nil
}

// ImportFile 导入单个Markdown文件
func (imp *Importer) ImportFile(ctx context.Context, filePath string) error {
	chunks, err := imp.chunker.ChunkMarkdown(filePath)
	if err != nil {
		return fmt.Errorf("分块失败: %w", err)
	}

	if len(chunks) == 0 {
		return fmt.Errorf("文件无有效内容")
	}

	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}

	vectors, err := imp.embedder.EmbedTexts(ctx, texts)
	if err != nil {
		return fmt.Errorf("Embedding失败: %w", err)
	}

	points := make([]qdrantPoint, len(chunks))
	for i, chunk := range chunks {
		points[i] = qdrantPoint{
			ID:      chunk.ID,
			Vector:  vectors[i],
			Payload: chunkPayload(chunk),
		}
	}

	return imp.store.AddPoints(ctx, points)
}

// chunkPayload 把 chunk 的正文与结构化元数据一起写入向量库，
// 检索时可通过 sectionPath/page/line/parentId 做父子回溯与上下文拼接。
func chunkPayload(chunk Chunk) map[string]string {
	payload := make(map[string]string, len(chunk.Metadata)+8)
	for k, v := range chunk.Metadata {
		payload[k] = v
	}
	payload["content"] = chunk.Content
	payload["source"] = chunk.Source
	if chunk.Question != "" {
		payload["question"] = chunk.Question
	}
	if chunk.Section != "" {
		payload["section"] = chunk.Section
	}
	if chunk.ContentType != "" {
		payload["contentType"] = chunk.ContentType
	}
	if len(chunk.SectionPath) > 0 {
		payload["sectionPath"] = strings.Join(chunk.SectionPath, " > ")
	}
	payload["seq"] = fmt.Sprintf("%d", chunk.Seq)
	payload["tokens"] = fmt.Sprintf("%d", chunk.TokenCount)
	if chunk.ParentID != "" {
		payload["parentId"] = chunk.ParentID
	}
	if chunk.PageStart > 0 {
		payload["pageStart"] = fmt.Sprintf("%d", chunk.PageStart)
		payload["pageEnd"] = fmt.Sprintf("%d", chunk.PageEnd)
	}
	if chunk.LineStart > 0 {
		payload["lineStart"] = fmt.Sprintf("%d", chunk.LineStart)
		payload["lineEnd"] = fmt.Sprintf("%d", chunk.LineEnd)
	}
	return payload
}

// scanMarkdownFiles 递归扫描目录下所有.md文件
func (imp *Importer) scanMarkdownFiles(dir string) ([]string, error) {
	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".md") {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}
