package rag

import (
	"context"
	"fmt"

	"github.com/meguminnnnnnnnn/go-openai"
)

// Embedder 文本向量化服务（基于DashScope OpenAI兼容接口）
type Embedder struct {
	client *openai.Client
	model  string
	dim    int
}

// NewEmbedder 创建Embedding服务
// 使用DashScope的OpenAI兼容接口（通义千问text-embedding-v2）
func NewEmbedder(apiKey, baseURL, model string, dim int) *Embedder {
	cfg := openai.DefaultConfig(apiKey)
	cfg.BaseURL = baseURL
	client := openai.NewClientWithConfig(cfg)
	return &Embedder{
		client: client,
		model:  model,
		dim:    dim,
	}
}

// EmbedTexts 批量文本向量化
// DashScope限制每次最多25条，自动分批处理
func (e *Embedder) EmbedTexts(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	const batchSize = 25
	var allEmbeddings [][]float32

	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}
		batch := texts[i:end]

		resp, err := e.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
			Model: openai.EmbeddingModel(e.model),
			Input: batch,
		})
		if err != nil {
			return nil, fmt.Errorf("Embedding API调用失败(batch %d-%d): %w", i, end, err)
		}

		for _, embedding := range resp.Data {
			vec := make([]float32, len(embedding.Embedding))
			for j, v := range embedding.Embedding {
				vec[j] = float32(v)
			}
			allEmbeddings = append(allEmbeddings, vec)
		}
	}

	return allEmbeddings, nil
}

// EmbedQuery 单条查询文本向量化
func (e *Embedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	vecs, err := e.EmbedTexts(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vecs) == 0 {
		return nil, fmt.Errorf("Embedding返回空结果")
	}
	return vecs[0], nil
}

// Dimension 向量维度
func (e *Embedder) Dimension() int {
	return e.dim
}
