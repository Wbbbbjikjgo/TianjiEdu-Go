package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Document 检索到的文档块
type Document struct {
	ID       string            `json:"id"`
	Content  string            `json:"content"`
	Source   string            `json:"source"`
	Question string            `json:"question"`
	Section  string            `json:"section"`
	Score    float64           `json:"score"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// QdrantStore Qdrant向量存储（REST API客户端）
type QdrantStore struct {
	baseURL    string
	collection string
	dim        int
	client     *http.Client
}

// NewQdrantStore 创建Qdrant向量存储
func NewQdrantStore(baseURL, collection string, dim int) *QdrantStore {
	return &QdrantStore{
		baseURL:    baseURL,
		collection: collection,
		dim:        dim,
		client:     &http.Client{Timeout: 30 * time.Second},
	}
}

// qdrantPoint Qdrant点数据结构
type qdrantPoint struct {
	ID      string            `json:"id"`
	Vector  []float32         `json:"vector"`
	Payload map[string]string `json:"payload"`
}

// AddPoints 批量添加向量点
func (s *QdrantStore) AddPoints(ctx context.Context, points []qdrantPoint) error {
	if len(points) == 0 {
		return nil
	}

	body := map[string]interface{}{
		"points": points,
	}
	jsonData, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}

	url := fmt.Sprintf("%s/collections/%s/points", s.baseURL, s.collection)
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("Qdrant请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Qdrant返回错误(%d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// Search 向量相似度搜索（余弦相似度）
func (s *QdrantStore) Search(ctx context.Context, queryVector []float32, topK int, filter map[string]string) ([]Document, error) {
	body := map[string]interface{}{
		"vector":       queryVector,
		"limit":        topK,
		"with_payload": true,
	}

	if len(filter) > 0 {
		conditions := make([]map[string]interface{}, 0, len(filter))
		for k, v := range filter {
			conditions = append(conditions, map[string]interface{}{
				"key": k,
				"match": map[string]interface{}{
					"value": v,
				},
			})
		}
		body["filter"] = map[string]interface{}{
			"must": conditions,
		}
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化失败: %w", err)
	}

	url := fmt.Sprintf("%s/collections/%s/points/search", s.baseURL, s.collection)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Qdrant搜索失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Qdrant搜索错误(%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Result []struct {
			ID      interface{}       `json:"id"`
			Version int               `json:"version"`
			Score   float64           `json:"score"`
			Payload map[string]string `json:"payload"`
		} `json:"result"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	docs := make([]Document, 0, len(result.Result))
	for _, r := range result.Result {
		docs = append(docs, Document{
			ID:       fmt.Sprintf("%v", r.ID),
			Content:  r.Payload["content"],
			Source:   r.Payload["source"],
			Question: r.Payload["question"],
			Section:  r.Payload["section"],
			Score:    r.Score,
			Metadata: r.Payload,
		})
	}

	return docs, nil
}

// CreateCollection 创建Qdrant集合
func (s *QdrantStore) CreateCollection(ctx context.Context) error {
	body := map[string]interface{}{
		"vectors": map[string]interface{}{
			"size":     s.dim,
			"distance": "Cosine",
		},
	}

	jsonData, err := json.Marshal(body)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/collections/%s", s.baseURL, s.collection)
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("创建集合失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("创建集合错误(%d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// CollectionExists 检查集合是否存在
func (s *QdrantStore) CollectionExists(ctx context.Context) (bool, error) {
	url := fmt.Sprintf("%s/collections/%s", s.baseURL, s.collection)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return false, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200, nil
}

// DeleteCollection 删除集合
func (s *QdrantStore) DeleteCollection(ctx context.Context) error {
	url := fmt.Sprintf("%s/collections/%s", s.baseURL, s.collection)
	req, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}
