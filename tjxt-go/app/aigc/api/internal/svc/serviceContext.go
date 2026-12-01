package svc

import (
	"context"
	"fmt"
	"strings"
	"time"

	"tjxt/app/aigc/a2a"
	"tjxt/app/aigc/agents"
	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/core"
	"tjxt/app/aigc/memory"
	"tjxt/app/aigc/orchestrator"
	"tjxt/app/aigc/rag"
	"tjxt/app/aigc/registry"
	"tjxt/app/aigc/skill"
	"tjxt/common/rpcmeta"
	"tjxt/pkg/nacos"
	"tjxt/pkg/observability"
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
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config    config.Config
	MongoDB   *mongo.Database
	DB        *gorm.DB
	ChatModel model.ToolCallingChatModel
	RedisMem  *memory.RedisMemory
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
	// A2A 多智能体运行时（工具/意图底层）
	A2A *a2a.Runtime
	// 主 Agent 编排（发现远程 Agent + A2A 调用）
	Orchestrator *orchestrator.MainAgent
	A2ADirectory *orchestrator.Directory
	// RAG知识库管线
	RAGPipeline *rag.Pipeline
}

// Options 启动模式：
//   - 默认：本进程启动注册中心 + 所有模块 Agent + 主 Agent
//   - StandaloneAgent 非空：本进程只启动该模块 Agent（供 agentd 独立进程使用）
type Options struct {
	StandaloneAgent string
	StandalonePort  int
}

func NewServiceContext(c config.Config) *ServiceContext {
	return NewServiceContextWithOptions(c, Options{})
}

func NewServiceContextWithOptions(c config.Config, opt Options) *ServiceContext {
	_, _ = observability.InitTracer("aigc-api")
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
		if cli, err := dial(c.SearchRpc.Target); err != nil {
			logx.Errorf("连接 Search RPC 失败: %v", err)
		} else {
			searchRpc = pbSearch.NewSearchServiceClient(cli.Conn())
		}
	}
	var courseRpc pbCourse.CourseServiceClient
	if c.CourseRpc.Target != "" {
		if cli, err := dial(c.CourseRpc.Target); err != nil {
			logx.Errorf("连接 Course RPC 失败: %v", err)
		} else {
			courseRpc = pbCourse.NewCourseServiceClient(cli.Conn())
		}
	}
	var tradeRpc pbTrade.TradeServiceClient
	if c.TradeRpc.Target != "" {
		if cli, err := dial(c.TradeRpc.Target); err != nil {
			logx.Errorf("连接 Trade RPC 失败: %v", err)
		} else {
			tradeRpc = pbTrade.NewTradeServiceClient(cli.Conn())
		}
	}
	var userRpc pbUser.UserServiceClient
	if c.UserRpc.Target != "" {
		if cli, err := dial(c.UserRpc.Target); err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			userRpc = pbUser.NewUserServiceClient(cli.Conn())
		}
	}
	var learningRpc pbLearning.LearningServiceClient
	if c.LearningRpc.Target != "" {
		if cli, err := dial(c.LearningRpc.Target); err != nil {
			logx.Errorf("连接 Learning RPC 失败: %v", err)
		} else {
			learningRpc = pbLearning.NewLearningServiceClient(cli.Conn())
		}
	}
	var examRpc pbExam.ExamServiceClient
	if c.ExamRpc.Target != "" {
		if cli, err := dial(c.ExamRpc.Target); err != nil {
			logx.Errorf("连接 Exam RPC 失败: %v", err)
		} else {
			examRpc = pbExam.NewExamServiceClient(cli.Conn())
		}
	}
	var promotionRpc pbPromotion.PromotionServiceClient
	if c.PromotionRpc.Target != "" {
		if cli, err := dial(c.PromotionRpc.Target); err != nil {
			logx.Errorf("连接 Promotion RPC 失败: %v", err)
		} else {
			promotionRpc = pbPromotion.NewPromotionServiceClient(cli.Conn())
		}
	}
	var remarkRpc pbRemark.RemarkServiceClient
	if c.RemarkRpc.Target != "" {
		if cli, err := dial(c.RemarkRpc.Target); err != nil {
			logx.Errorf("连接 Remark RPC 失败: %v", err)
		} else {
			remarkRpc = pbRemark.NewRemarkServiceClient(cli.Conn())
		}
	}
	var messageRpc pbMessage.MessageServiceClient
	if c.MessageRpc.Target != "" {
		if cli, err := dial(c.MessageRpc.Target); err != nil {
			logx.Errorf("连接 Message RPC 失败: %v", err)
		} else {
			messageRpc = pbMessage.NewMessageServiceClient(cli.Conn())
		}
	}
	var authRpc pbAuth.AuthServiceClient
	if c.AuthRpc.Target != "" {
		if cli, err := dial(c.AuthRpc.Target); err != nil {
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
	// 会话上下文用 Redis 持久化（进程重启不丢 pending/多轮状态）
	rdb := redis.NewClient(&redis.Options{Addr: c.Redis.Host, Password: c.Redis.Pass})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		logx.Errorf("Redis 不可用，会话上下文将仅保存在内存: %v", err)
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
		Message: messageRpc, Auth: authRpc, Knowledge: ragPipeline,
	}
	runtime := a2a.BuildRuntime(a2aClients, fmt.Sprintf("http://localhost:%d", c.Port))

	// 会话持久化到 MongoDB（复用原有 sessions / chat_record 集合）
	persistFn := func(convId, question, answer string) {
		ctx := context.Background()
		chatColl := db.Collection("chat_record")
		filter := bson.M{"conversationId": convId}
		update := bson.M{"$push": bson.M{"messages": bson.M{"$each": []string{question, answer}}}}
		res, err := chatColl.UpdateOne(ctx, filter, update)
		if err != nil || res.MatchedCount == 0 {
			_, _ = chatColl.InsertOne(ctx, bson.M{
				"_id": primitive.NewObjectID(), "conversationId": convId, "messages": []string{question, answer},
			})
		}
		now := time.Now().UnixMilli()
		title := question
		if len([]rune(title)) > 20 {
			title = string([]rune(title)[:20]) + "..."
		}
		opts := options.Update().SetUpsert(true)
		_, _ = db.Collection("sessions").UpdateOne(ctx, bson.M{"conversationId": convId}, bson.M{
			"$set":         bson.M{"updateTime": now},
			"$setOnInsert": bson.M{"conversationId": convId, "title": title, "createTime": now},
		}, opts)
	}

	// ===== A2A 基础参数 =====
	a2aHost := c.A2A.Host
	if a2aHost == "" {
		a2aHost = "127.0.0.1"
	}
	registryURL := fmt.Sprintf("http://%s:%d", a2aHost, c.A2A.RegistryPort)
	heartbeat := time.Duration(c.A2A.Heartbeat) * time.Second
	if heartbeat <= 0 {
		heartbeat = 30 * time.Second
	}

	// ===== 独立 Agent 进程模式（agentd）：只启动一个模块 Agent，不启动注册中心/主编排 =====
	if opt.StandaloneAgent != "" {
		port := opt.StandalonePort
		if port <= 0 {
			port = c.A2A.AgentBasePort
		}
		if _, _, ok := agents.StartOne(runtime, chatModel, opt.StandaloneAgent, a2aHost, port, registryURL, heartbeat); !ok {
			panic("未知 Agent: " + opt.StandaloneAgent)
		}
		logx.Infof("独立 Agent [%s] 启动在 %s:%d（注册中心 %s）", opt.StandaloneAgent, a2aHost, port, registryURL)
		return &ServiceContext{
			Config: c, MongoDB: db, DB: gormDB, ChatModel: chatModel, RedisMem: redisMem,
			SearchRpc: searchRpc, CourseRpc: courseRpc, TradeRpc: tradeRpc, UserRpc: userRpc,
			LearningRpc: learningRpc, ExamRpc: examRpc, PromotionRpc: promotionRpc, RemarkRpc: remarkRpc,
			MessageRpc: messageRpc, AuthRpc: authRpc, A2A: runtime, RAGPipeline: ragPipeline,
		}
	}

	// ===== 启动真实 A2A：注册中心 + 每模块一个 HTTP Agent + 主 Agent 编排 =====
	regServer := registry.NewServer(90 * time.Second)
	regServer.Start(fmt.Sprintf("%s:%d", a2aHost, c.A2A.RegistryPort))
	var agentURLs map[string]string
	if c.A2A.StartLocalAgents {
		_, agentURLs = agents.StartAll(runtime, chatModel, a2aHost, registryURL, c.A2A.AgentBasePort, heartbeat)
	} else {
		// Agent 由独立 agentd 进程提供，静态回退为空，完全依赖注册中心发现
		agentURLs = map[string]string{}
	}
	directory := orchestrator.NewDirectory(registryURL, agentURLs)
	mainAgent := orchestrator.NewMainAgent(chatModel, directory, core.NewRedisContextManager(rdb, 30*time.Minute))
	mainAgent.Persist = persistFn

	// ===== 将每个 Agent 名片注册到 Nacos（可选的服务发现） =====
	if nc, err := nacos.NewNamingClient(c.Nacos); err != nil {
		logx.Errorf("A2A Agent 注册 Nacos 失败: %v", err)
	} else {
		for _, item := range runtime.Registry.List() {
			name, _ := item["name"].(string)
			url := agentURLs[name]
			skills, _ := item["skills"].([]string)
			nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
				ServiceName: "a2a-agent-" + name,
				Port:        uint64(c.Port),
				Group:       c.Nacos.Group,
				Metadata:    map[string]string{"type": "a2a-agent", "url": url, "skills": strings.Join(skills, ",")},
			})
		}
	}

	return &ServiceContext{
		Config:       c,
		MongoDB:      db,
		DB:           gormDB,
		ChatModel:    chatModel,
		RedisMem:     redisMem,
		SearchRpc:    searchRpc,
		CourseRpc:    courseRpc,
		TradeRpc:     tradeRpc,
		UserRpc:      userRpc,
		LearningRpc:  learningRpc,
		ExamRpc:      examRpc,
		PromotionRpc: promotionRpc,
		RemarkRpc:    remarkRpc,
		MessageRpc:   messageRpc,
		AuthRpc:      authRpc,
		A2A:          runtime,
		Orchestrator: mainAgent,
		A2ADirectory: directory,
		RAGPipeline:  ragPipeline,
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
// dial 创建 RPC 客户端，并注入 user-info/request-id 透传拦截器
func dial(target string) (zrpc.Client, error) {
	return zrpc.NewClient(
		zrpc.RpcClientConf{Target: target, NonBlock: true},
		zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor),
	)
}
