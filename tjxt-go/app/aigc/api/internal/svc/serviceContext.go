package svc

import (
	"context"
	"time"

	"tjxt/app/aigc/agent"
	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/memory"
	"tjxt/app/aigc/rag"
	"tjxt/app/aigc/skill"
	aigctool "tjxt/app/aigc/tool"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino-ext/components/model/qwen"
	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config     config.Config
	MongoDB    *mongo.Database
	DB         *gorm.DB
	ChatModel  model.ToolCallingChatModel
	RedisMem   *memory.RedisMemory
	CourseTool tool.InvokableTool
	// 多智能体
	RouteAgent     *agent.RouteAgent
	ChatAgent      *agent.ChatAgent
	RecommendAgent *agent.RecommendAgent
	BuyAgent       *agent.BuyAgent
	// RAG知识库管线
	RAGPipeline *rag.Pipeline
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化 MongoDB
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(c.MongoDB.URI))
	if err != nil {
		panic("MongoDB连接失败: " + err.Error())
	}
	db := mongoClient.Database(c.MongoDB.DB)

	// 初始化 MySQL
	gormDB, err := gorm.Open(mysql.Open(c.MySQL.DSN), &gorm.Config{})
	if err != nil {
		panic("MySQL连接失败: " + err.Error())
	}

	// 初始化 Qwen ChatModel（DashScope/通义千问）
	chatModel, err := qwen.NewChatModel(context.Background(), &qwen.ChatModelConfig{
		APIKey:  c.AI.DashScope.ApiKey,
		Model:   c.AI.DashScope.Model,
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
	})
	if err != nil {
		panic("Qwen初始化失败: " + err.Error())
	}

	// 初始化 Redis Memory
	redisMem := memory.NewRedisMemory(&memory.RedisMemoryConfig{
		Addr:     c.Redis.Host,
		Password: c.Redis.Pass,
	})

	// 初始化课程查询工具
	courseTool := aigctool.NewCourseTool(func(ctx context.Context, params *aigctool.CourseQueryParams) (*aigctool.CourseQueryResult, error) {
		return queryCoursesFromDB(gormDB, params)
	})

	// ===== 初始化多智能体 =====
	// 路由Agent：根据用户意图分发到对应子智能体
	routeAgent := agent.NewRouteAgent(chatModel)

	// 通用对话Agent（携带课程查询工具）
	chatAgent, err := agent.NewChatAgent(context.Background(), &agent.ChatAgentConfig{
		ChatModel: chatModel,
		RedisMem:  redisMem,
		Tools:     []tool.BaseTool{courseTool},
	})
	if err != nil {
		logx.Errorf("创建ChatAgent失败: %v", err)
	}

	// 课程推荐Agent
	recommendAgent, err := agent.NewRecommendAgent(context.Background(), &agent.RecommendAgentConfig{
		ChatModel:  chatModel,
		RedisMem:   redisMem,
		CourseTool: courseTool,
	})
	if err != nil {
		logx.Errorf("创建RecommendAgent失败: %v", err)
	}

	// 购买引导Agent
	buyAgent, err := agent.NewBuyAgent(context.Background(), &agent.BuyAgentConfig{
		ChatModel:  chatModel,
		RedisMem:   redisMem,
		CourseTool: courseTool,
	})
	if err != nil {
		logx.Errorf("创建BuyAgent失败: %v", err)
	}

	// ===== 初始化 Skill + MCP + Tool 系统 =====
	mcpEndpoints := map[string]string{}
	if c.MCP != nil {
		for name, endpoint := range c.MCP {
			mcpEndpoints[name] = endpoint
		}
	}
	skill.Init(gormDB, mcpEndpoints, c.SkillDataDir)

	// ===== 初始化 RAG 知识库管线 =====
	var ragPipeline *rag.Pipeline
	if c.RAG.Enabled {
		ragPipeline = initRAGPipeline(c)
	}

	return &ServiceContext{
		Config:         c,
		MongoDB:        db,
		DB:             gormDB,
		ChatModel:      chatModel,
		RedisMem:       redisMem,
		CourseTool:     courseTool,
		RouteAgent:     routeAgent,
		ChatAgent:      chatAgent,
		RecommendAgent: recommendAgent,
		BuyAgent:       buyAgent,
		RAGPipeline:    ragPipeline,
	}
}

// initRAGPipeline 初始化RAG知识库管线
func initRAGPipeline(c config.Config) *rag.Pipeline {
	// Embedding API Key默认复用DashScope
	embeddingKey := c.RAG.EmbeddingAPIKey
	if embeddingKey == "" {
		embeddingKey = c.AI.DashScope.ApiKey
	}

	embedder := rag.NewEmbedder(
		embeddingKey,
		c.RAG.EmbeddingBase,
		c.RAG.EmbeddingModel,
		c.RAG.EmbeddingDim,
	)

	store := rag.NewQdrantStore(
		c.RAG.QdrantURL,
		c.RAG.QdrantCollection,
		c.RAG.EmbeddingDim,
	)

	cache := rag.NewCache(
		c.Redis.Host,
		c.Redis.Pass,
		time.Hour,
	)

	reranker := rag.NewReranker(
		c.RAG.CohereAPIKey,
		c.RAG.RerankModel,
		c.RAG.RerankTopN,
	)

	pipeline := rag.NewPipeline(
		embedder, store, cache, reranker,
		c.RAG.SearchTopK,
		c.RAG.RerankTopN,
	)

	logx.Infof("[RAG] 知识库管线初始化完成: Qdrant=%s, Collection=%s, Dim=%d",
		c.RAG.QdrantURL, c.RAG.QdrantCollection, c.RAG.EmbeddingDim)

	return pipeline
}

// queryCoursesFromDB 从数据库查询课程（供Tool调用）
func queryCoursesFromDB(db *gorm.DB, params *aigctool.CourseQueryParams) (*aigctool.CourseQueryResult, error) {
	type Course struct {
		ID            int64  `gorm:"column:id"`
		Name          string `gorm:"column:name"`
		CoverUrl      string `gorm:"column:cover_url"`
		Price         int    `gorm:"column:price"`
		Free          int    `gorm:"column:free"`
		Score         int    `gorm:"column:score"`
		SectionNum    int    `gorm:"column:section_num"`
		MediaDuration int    `gorm:"column:media_duration"`
	}

	query := db.Table("course").Where("deleted = 0 AND status = 2") // 上架的课程
	if params.Keyword != "" {
		query = query.Where("name LIKE ?", "%"+params.Keyword+"%")
	}
	if params.Free != nil && *params.Free {
		query = query.Where("free = 1")
	}

	var courses []Course
	query.Limit(params.PageSize).Find(&courses)

	result := &aigctool.CourseQueryResult{
		Courses: make([]aigctool.CourseInfo, 0, len(courses)),
		Total:   len(courses),
	}
	for _, c := range courses {
		result.Courses = append(result.Courses, aigctool.CourseInfo{
			ID:            c.ID,
			Name:          c.Name,
			CoverUrl:      c.CoverUrl,
			Price:         c.Price,
			Free:          c.Free,
			Score:         c.Score,
			SectionNum:    c.SectionNum,
			MediaDuration: c.MediaDuration,
		})
	}
	return result, nil
}
