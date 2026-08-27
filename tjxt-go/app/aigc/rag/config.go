package rag

import "time"

// Config RAG系统完整配置
type Config struct {
	// Embedding配置（DashScope OpenAI兼容接口）
	EmbeddingAPIKey string `json:",optional"`
	EmbeddingModel  string `json:",default=text-embedding-v2"`
	EmbeddingBase   string `json:",default=https://dashscope.aliyuncs.com/compatible-mode/v1"`
	EmbeddingDim    int    `json:",default=1536"`

	// Qdrant向量数据库
	QdrantURL        string `json:",default=http://localhost:6333"`
	QdrantCollection string `json:",default=rag_knowledge"`

	// Cohere Rerank重排序
	CohereAPIKey string `json:",optional"`
	RerankModel  string `json:",default=rerank-multilingual-v2.0"`
	RerankTopN   int    `json:",default=3"`

	// Redis缓存
	RedisAddr     string
	RedisPassword string
	CacheTTL      time.Duration `json:",default=3600"` // 缓存TTL（秒）

	// 知识库文档目录
	KnowledgeBaseDir string `json:",optional"`

	// 检索参数
	SearchTopK int `json:",default=10"` // 检索候选数量
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		EmbeddingModel:   "text-embedding-v2",
		EmbeddingBase:    "https://dashscope.aliyuncs.com/compatible-mode/v1",
		EmbeddingDim:     1536,
		QdrantURL:        "http://localhost:6333",
		QdrantCollection: "rag_knowledge",
		RerankModel:      "rerank-multilingual-v2.0",
		RerankTopN:       3,
		CacheTTL:         time.Hour,
		SearchTopK:       10,
	}
}
