package config

import (
	"github.com/zeromicro/go-zero/rest"
	"tjxt/pkg/nacos"
)

type Config struct {
	rest.RestConf
	Nacos nacos.NacosConfig
	AI    struct {
		// Mock=true 时使用内置模拟 ChatModel，无需任何大模型 API Key 即可跑通全链路
		Mock      bool `json:",default=false"`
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
	// 后端 HTTP API 调用配置（Agent 把每个模块的 API 路由当工具用）
	API struct {
		Gateway string `json:",default=http://localhost:10010"`
		Mock    bool   `json:",default=true"` // true=拦截返回模拟数据（无后端/无 API key 也能跑通链路）
		Timeout int    `json:",default=20"`
	} `json:",optional"`
	// 外部 MCP 服务器（来自 mcpmarket 等，标准 stdio 配置）
	MCP map[string]MCPEntry `json:",optional"`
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

// MCPEntry 一个外部 MCP 服务器的标准配置（对齐 mcpmarket / Claude Desktop）。
type MCPEntry struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,optional"`
}
