package config

import (
	"github.com/zeromicro/go-zero/rest"
	"tjxt/pkg/nacos"
)

type Config struct {
	rest.RestConf
	Nacos nacos.NacosConfig
	AI    struct {
		DashScope struct {
			ApiKey string
			Model  string
		}
		DeepSeek struct {
			ApiKey  string
			BaseUrl string
			Model   string
		}
	}
	MongoDB struct {
		URI string
		DB  string
	}
	MySQL struct {
		DSN string
	}
	Redis struct {
		Host string
		Type string
		Pass string
	}
	// 依赖的其它模块 RPC（对齐 Java aigc 对 CourseClient/TradeClient 的使用，另补 User/Learning）
	SearchRpc struct {
		Target string
	}
	CourseRpc struct {
		Target string
	}
	TradeRpc struct {
		Target string
	}
	UserRpc struct {
		Target string
	}
	LearningRpc struct {
		Target string
	}
	ExamRpc struct {
		Target string
	}
	PromotionRpc struct {
		Target string
	}
	RemarkRpc struct {
		Target string
	}
	MessageRpc struct {
		Target string
	}
	AuthRpc struct {
		Target string
	}
	// A2A 真实协议编排：注册中心 + 各模块 Agent 独立 HTTP 服务
	A2A struct {
		Host          string `json:",default=127.0.0.1"`
		RegistryPort  int    `json:",default=5000"`
		AgentBasePort int    `json:",default=6001"`
		Heartbeat     int    `json:",default=30"`
		// StartLocalAgents 是否在本进程内启动各模块 Agent；false 表示由 agentd 独立进程提供
		StartLocalAgents bool `json:",default=true"`
	}
	// MCP外部技能服务器（可选）name -> endpoint
	MCP map[string]string `json:",optional"`
	// Skill数据目录（.md技能文件存储位置）
	SkillDataDir string `json:",optional"`
	// RAG知识库配置
	RAG struct {
		EmbeddingAPIKey  string `json:",optional"` // Embedding API Key（默认复用DashScope）
		EmbeddingModel   string `json:",default=text-embedding-v2"`
		EmbeddingBase    string `json:",default=https://dashscope.aliyuncs.com/compatible-mode/v1"`
		EmbeddingDim     int    `json:",default=1536"`
		QdrantURL        string `json:",default=http://localhost:6333"`
		QdrantCollection string `json:",default=rag_knowledge"`
		CohereAPIKey     string `json:",optional"` // Cohere Rerank API Key
		RerankModel      string `json:",default=rerank-multilingual-v2.0"`
		RerankTopN       int    `json:",default=3"`
		SearchTopK       int    `json:",default=10"`
		KnowledgeBaseDir string `json:",optional"`      // 知识库文档目录
		Enabled          bool   `json:",default=false"` // 是否启用RAG
	} `json:",optional"`
}
