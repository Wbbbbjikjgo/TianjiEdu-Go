package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// Reranker Cohere Rerank重排序服务
// 对向量检索的候选结果进行精准排序，提升最终上下文质量
type Reranker struct {
	apiKey  string
	model   string
	baseURL string
	topN    int
	client  *http.Client
}

// NewReranker 创建Cohere Rerank服务
func NewReranker(apiKey, model string, topN int) *Reranker {
	return &Reranker{
		apiKey:  apiKey,
		model:   model,
		baseURL: "https://api.cohere.ai/v1",
		topN:    topN,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// Rerank 对候选文档进行重排序
// 将query和候选文档发送给Cohere Rerank API，按相关性分数降序排列
func (r *Reranker) Rerank(ctx context.Context, query string, docs []Document) ([]Document, error) {
	if len(docs) == 0 {
		return nil, nil
	}

	if r.apiKey == "" {
		// 无API Key时跳过重排序，直接截取前N个
		if len(docs) > r.topN {
			return docs[:r.topN], nil
		}
		return docs, nil
	}

	// 提取文档文本
	docTexts := make([]string, len(docs))
	for i, doc := range docs {
		docTexts[i] = doc.Content
	}

	// Cohere Rerank API限制每次最多处理1000条，分批处理
	const maxBatch = 100
	type scoredDoc struct {
		doc   Document
		score float64
	}
	var allScored []scoredDoc

	for i := 0; i < len(docTexts); i += maxBatch {
		end := i + maxBatch
		if end > len(docTexts) {
			end = len(docTexts)
		}
		batch := docTexts[i:end]

		reqBody := map[string]interface{}{
			"query":            query,
			"documents":        batch,
			"model":            r.model,
			"top_n":            len(batch),
			"return_documents": false,
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("序列化Rerank请求失败: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, "POST", r.baseURL+"/rerank", bytes.NewReader(jsonData))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+r.apiKey)

		resp, err := r.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("Cohere Rerank请求失败: %w", err)
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("读取Rerank响应失败: %w", err)
		}

		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("Cohere Rerank错误(%d): %s", resp.StatusCode, string(respBody))
		}

		var result struct {
			Results []struct {
				Index          int     `json:"index"`
				RelevanceScore float64 `json:"relevance_score"`
			} `json:"results"`
		}

		if err := json.Unmarshal(respBody, &result); err != nil {
			return nil, fmt.Errorf("解析Rerank响应失败: %w", err)
		}

		for _, r := range result.Results {
			if r.Index+i < len(docs) {
				allScored = append(allScored, scoredDoc{
					doc:   docs[r.Index+i],
					score: r.RelevanceScore,
				})
			}
		}
	}

	// 按相关性分数降序排列
	sort.Slice(allScored, func(i, j int) bool {
		return allScored[i].score > allScored[j].score
	})

	// 取top_n
	topN := r.topN
	if topN > len(allScored) {
		topN = len(allScored)
	}

	result := make([]Document, topN)
	for i := 0; i < topN; i++ {
		result[i] = allScored[i].doc
		result[i].Score = allScored[i].score
	}

	return result, nil
}
