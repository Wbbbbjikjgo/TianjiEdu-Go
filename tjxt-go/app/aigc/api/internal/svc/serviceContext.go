package svc

import (
	"context"
	"fmt"
	"time"

	"tjxt/app/aigc/a2a"
	"tjxt/app/aigc/agent"
	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/memory"
	"tjxt/app/aigc/rag"
	"tjxt/app/aigc/skill"
	aigctool "tjxt/app/aigc/tool"
	pbAuth "tjxt/rpc/auth"
	pbCourse "tjxt/rpc/course"
	pbExam "tjxt/rpc/exam"
	pbLearning "tjxt/rpc/learning"
	pbMessage "tjxt/rpc/message"
	pbPromotion "tjxt/rpc/promotion"
	pbRemark "tjxt/rpc/remark"
	pbSearch "tjxt/rpc/search"
	pbTrade "tjxt/rpc/trade"
	pbUser "tjxt/rpc/user"

	"github.com/cloudwego/eino-ext/components/model/qwen"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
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
	// 依赖的其它模块 RPC
	SearchRpc    pbSearch.SearchServiceClient
	CourseRpc    pbCourse.CourseServiceClient
	TradeRpc     pbTrade.TradeServiceClient
	UserRpc      pbUser.UserServiceClient
	LearningRpc  pbLearning.LearningServiceClient
	ExamRpc      pbExam.ExamServiceClient
	PromotionRpc pbPromotion.PromotionServiceClient
	RemarkRpc    pbRemark.RemarkServiceClient
	MessageRpc   pbMessage.MessageServiceClient
	AuthRpc      pbAuth.AuthServiceClient
	// A2A 多智能体运行时
	A2A *a2a.Runtime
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

	// 初始化依赖的其它模块 RPC 客户端：课程搜索走 Search(查ID) + Course(查详情)
	var searchRpc pbSearch.SearchServiceClient
	if c.SearchRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.SearchRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Search RPC 失败: %v", err)
		} else {
			searchRpc = pbSearch.NewSearchServiceClient(cli.Conn())
		}
	}
	var courseRpc pbCourse.CourseServiceClient
	if c.CourseRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.CourseRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Course RPC 失败: %v", err)
		} else {
			courseRpc = pbCourse.NewCourseServiceClient(cli.Conn())
		}
	}
	var tradeRpc pbTrade.TradeServiceClient
	if c.TradeRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.TradeRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Trade RPC 失败: %v", err)
		} else {
			tradeRpc = pbTrade.NewTradeServiceClient(cli.Conn())
		}
	}
	var userRpc pbUser.UserServiceClient
	if c.UserRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.UserRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			userRpc = pbUser.NewUserServiceClient(cli.Conn())
		}
	}
	var learningRpc pbLearning.LearningServiceClient
	if c.LearningRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.LearningRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Learning RPC 失败: %v", err)
		} else {
			learningRpc = pbLearning.NewLearningServiceClient(cli.Conn())
		}
	}
	var examRpc pbExam.ExamServiceClient
	if c.ExamRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.ExamRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Exam RPC 失败: %v", err)
		} else {
			examRpc = pbExam.NewExamServiceClient(cli.Conn())
		}
	}
	var promotionRpc pbPromotion.PromotionServiceClient
	if c.PromotionRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.PromotionRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Promotion RPC 失败: %v", err)
		} else {
			promotionRpc = pbPromotion.NewPromotionServiceClient(cli.Conn())
		}
	}
	var remarkRpc pbRemark.RemarkServiceClient
	if c.RemarkRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.RemarkRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Remark RPC 失败: %v", err)
		} else {
			remarkRpc = pbRemark.NewRemarkServiceClient(cli.Conn())
		}
	}
	var messageRpc pbMessage.MessageServiceClient
	if c.MessageRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.MessageRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Message RPC 失败: %v", err)
		} else {
			messageRpc = pbMessage.NewMessageServiceClient(cli.Conn())
		}
	}
	var authRpc pbAuth.AuthServiceClient
	if c.AuthRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.AuthRpc.Target, NonBlock: true}); err != nil {
			logx.Errorf("连接 Auth RPC 失败: %v", err)
		} else {
			authRpc = pbAuth.NewAuthServiceClient(cli.Conn())
		}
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

	// 初始化课程查询工具（优先走 RPC）
	courseTool := aigctool.NewCourseTool(func(ctx context.Context, params *aigctool.CourseQueryParams) (*aigctool.CourseQueryResult, error) {
		return queryCourses(ctx, gormDB, searchRpc, courseRpc, params)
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
	skill.Init(gormDB, searchRpc, courseRpc, tradeRpc, userRpc, learningRpc, mcpEndpoints, c.SkillDataDir)

	// ===== 初始化 RAG 知识库管线 =====
	var ragPipeline *rag.Pipeline
	if c.RAG.Enabled {
		ragPipeline = initRAGPipeline(c)
	}

	// ===== 初始化 A2A 多智能体运行时（每个模块一个 Agent） =====
	a2aClients := &a2a.Clients{
		Course: courseRpc, Trade: tradeRpc, User: userRpc, Learning: learningRpc,
		Exam: examRpc, Promotion: promotionRpc, Remark: remarkRpc, Search: searchRpc,
		Message: messageRpc, Auth: authRpc,
	}
	rdb := redis.NewClient(&redis.Options{Addr: c.Redis.Host, Password: c.Redis.Pass})
	runtime := a2a.BuildRuntime(a2aClients, chatModel, fmt.Sprintf("http://localhost:%d", c.Port), rdb)

	return &ServiceContext{
		Config:         c,
		MongoDB:        db,
		DB:             gormDB,
		ChatModel:      chatModel,
		RedisMem:       redisMem,
		CourseTool:     courseTool,
		SearchRpc:      searchRpc,
		CourseRpc:      courseRpc,
		TradeRpc:       tradeRpc,
		UserRpc:        userRpc,
		LearningRpc:    learningRpc,
		ExamRpc:        examRpc,
		PromotionRpc:   promotionRpc,
		RemarkRpc:      remarkRpc,
		MessageRpc:     messageRpc,
		AuthRpc:        authRpc,
		A2A:            runtime,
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

// queryCourses 课程查询：优先走 Search RPC(查ID) + Course RPC(查详情)，失败降级查库
func queryCourses(
	ctx context.Context,
	db *gorm.DB,
	searchRpc pbSearch.SearchServiceClient,
	courseRpc pbCourse.CourseServiceClient,
	params *aigctool.CourseQueryParams,
) (*aigctool.CourseQueryResult, error) {
	if searchRpc != nil && courseRpc != nil && params.Keyword != "" {
		idsResp, err := searchRpc.QueryCoursesIdByName(ctx, &pbSearch.KeywordReq{Keyword: params.Keyword})
		if err == nil && len(idsResp.Ids) > 0 {
			limit := params.PageSize
			if limit <= 0 {
				limit = 5
			}
			ids := idsResp.Ids
			if len(ids) > limit {
				ids = ids[:limit]
			}

			result := &aigctool.CourseQueryResult{Courses: make([]aigctool.CourseInfo, 0, len(ids))}
			for _, id := range ids {
				info, err := courseRpc.GetSearchInfo(ctx, &pbCourse.CourseIdReq{Id: id})
				if err != nil {
					continue
				}
				if params.Free != nil && *params.Free && !info.Free {
					continue
				}
				result.Courses = append(result.Courses, aigctool.CourseInfo{
					ID:            info.Id,
					Name:          info.Name,
					CoverUrl:      info.CoverUrl,
					Price:         int(info.Price),
					Free:          boolToInt(info.Free),
					Score:         int(info.Score),
					SectionNum:    int(info.Sections),
					MediaDuration: 0,
				})
			}
			result.Total = len(result.Courses)
			if result.Total > 0 {
				return result, nil
			}
		}
	}

	return queryCoursesFromDB(db, params)
}

// queryCoursesFromDB 从数据库查询课程（RPC 不可用时的降级实现）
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

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
