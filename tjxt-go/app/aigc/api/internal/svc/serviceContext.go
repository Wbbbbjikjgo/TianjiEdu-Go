package svc

import (
	"context"
	"fmt"
	"strings"
	"time"

	"tjxt/app/aigc/agents"
	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/core"
	"tjxt/app/aigc/memory"
	"tjxt/app/aigc/mockmodel"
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
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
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
	// APITools 后端各模块 API 工具目录
	APITools *apitools.Registry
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
	var db *mongo.Database
	if mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(c.MongoDB.URI)); err != nil {
		logx.Errorf("MongoDB连接失败，会话/历史功能不可用: %v", err)
	} else {
		db = mongoClient.Database(c.MongoDB.DB)
	}

	// 初始化 MySQL（失败不 panic，仅相关依赖库功能不可用）
	var gormDB *gorm.DB
	if g, err := gorm.Open(mysql.Open(c.MySQL.DSN), &gorm.Config{}); err != nil {
		logx.Errorf("MySQL连接失败，部分依赖数据库的功能不可用: %v", err)
	} else {
		gormDB = g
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

	// 初始化 ChatModel：Mock 或未配置 Key 时使用内置模拟模型（无需任何 API Key 即可跑通）
	var chatModel model.ToolCallingChatModel
	if c.AI.Mock || strings.TrimSpace(c.AI.DashScope.ApiKey) == "" {
		chatModel = mockmodel.New()
		logx.Infof("[AI] 使用内置模拟模型（AI.Mock=true 或未配置 Key）")
	} else {
		cm, err := qwen.NewChatModel(context.Background(), &qwen.ChatModelConfig{
			APIKey:  c.AI.DashScope.ApiKey,
			Model:   c.AI.DashScope.Model,
			BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		})
		if err != nil {
			panic("Qwen初始化失败: " + err.Error())
		}
		chatModel = cm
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

	// ===== 后端 API 工具层：每个模块所有 HTTP 路由 -> eino tool（Mock 模式无需后端即可跑通）=====
	apiExec := apitools.NewExecutor(c.API.Gateway, c.API.Mock)
	if c.API.Timeout > 0 {
		apiExec.Timeout = time.Duration(c.API.Timeout) * time.Second
	}
	apiTools := apitools.NewRegistry(apiExec)

	// ===== Skill（按需加载）+ 外部 MCP（mcpmarket 等标准 stdio）=====
	mcpConfigs := map[string]skill.MCPServerConfig{}
	for name, entry := range c.MCP {
		mcpConfigs[name] = skill.MCPServerConfig{Command: entry.Command, Args: entry.Args, Env: entry.Env}
	}
	skill.Init(chatModel, mcpConfigs, c.SkillDataDir)

	// ===== 初始化 RAG 知识库管线；若有 Embedding 则同时用于技能语义匹配 =====
	var ragPipeline *rag.Pipeline
	if c.RAG.Enabled {
		var emb *rag.Embedder
		ragPipeline, emb = initRAGPipeline(c)
		// 模拟模式不接真实 Embedding（避免无 Key 时的网络调用），技能匹配走本地余弦
		if emb != nil && skill.GetManager() != nil && !c.AI.Mock {
			skill.GetManager().SetEmbedder(ragEmbedderAdapter{e: emb})
		}
	}

	// 知识库作为额外工具交给主 Agent（保留 RAG 能力）
	var extraTools []tool.BaseTool
	// 技能脚本执行 + 文件增删改查沙箱工具（技能根目录内），随主 Agent 注册
	if mgr := skill.GetManager(); mgr != nil {
		extraTools = append(extraTools, apitools.SkillSandboxTools(mgr.DataDir())...)
	}
	if ragPipeline != nil {
		pipeline := ragPipeline
		extraTools = append(extraTools, &apitools.FuncTool{
			Name: "search_knowledge",
			Desc: "检索天机学堂知识库（平台介绍、售后、活动、规则、社区等）",
			Params: map[string]*schema.ParameterInfo{
				"question": {Type: schema.String, Desc: "要检索的问题", Required: true},
			},
			Run: func(ctx context.Context, args map[string]any) (any, error) {
				q, _ := args["question"].(string)
				res, err := pipeline.Query(ctx, q)
				if err != nil {
					return nil, err
				}
				docs := make([]map[string]any, 0, len(res.Documents))
				for _, d := range res.Documents {
					docs = append(docs, map[string]any{"source": d.Source, "content": d.Content, "score": d.Score})
				}
				return map[string]any{"total": len(docs), "documents": docs}, nil
			},
		})
	}

	// 会话持久化到 MongoDB（复用原有 sessions / chat_record 集合）
	persistFn := func(convId, question, answer string) {
		if db == nil {
			return
		}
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
		if _, _, ok := agents.StartOne(apiTools, chatModel, opt.StandaloneAgent, a2aHost, port, registryURL, heartbeat); !ok {
			panic("未知 Agent: " + opt.StandaloneAgent)
		}
		logx.Infof("独立 Agent [%s] 启动在 %s:%d（注册中心 %s）", opt.StandaloneAgent, a2aHost, port, registryURL)
		return &ServiceContext{
			Config: c, MongoDB: db, DB: gormDB, ChatModel: chatModel, RedisMem: redisMem,
			SearchRpc: searchRpc, CourseRpc: courseRpc, TradeRpc: tradeRpc, UserRpc: userRpc,
			LearningRpc: learningRpc, ExamRpc: examRpc, PromotionRpc: promotionRpc, RemarkRpc: remarkRpc,
			MessageRpc: messageRpc, AuthRpc: authRpc, APITools: apiTools, RAGPipeline: ragPipeline,
		}
	}

	// ===== 启动真实 A2A：注册中心 + 每模块一个 HTTP Agent + 主 Agent 编排 =====
	regServer := registry.NewServer(90 * time.Second)
	regServer.Start(fmt.Sprintf("%s:%d", a2aHost, c.A2A.RegistryPort))
	var agentURLs map[string]string
	if c.A2A.StartLocalAgents {
		_, agentURLs = agents.StartAll(apiTools, chatModel, a2aHost, registryURL, c.A2A.AgentBasePort, heartbeat)
	} else {
		// Agent 由独立 agentd 进程提供，静态回退为空，完全依赖注册中心发现
		agentURLs = map[string]string{}
	}
	directory := orchestrator.NewDirectory(registryURL, agentURLs)
	mainAgent := orchestrator.NewMainAgent(context.Background(), orchestrator.MainAgentConfig{
		ChatModel:  chatModel,
		Tools:      apiTools,
		Skills:     skill.GetManager(),
		MCP:        skill.GetMCPRegistry(),
		Context:    core.NewRedisContextManager(rdb, 30*time.Minute),
		Directory:  directory,
		Redis:      rdb,
		Persist:    persistFn,
		ExtraTools: extraTools,
	})

	// ===== 将每个 Agent 名片注册到 Nacos（可选的服务发现） =====
	if nc, err := nacos.NewNamingClient(c.Nacos); err != nil {
		logx.Errorf("A2A Agent 注册 Nacos 失败: %v", err)
	} else {
		for _, name := range apiTools.Modules() {
			url := agentURLs[name]
			skills := make([]string, 0)
			for _, rt := range apiTools.RoutesOfModule(name) {
				skills = append(skills, rt.ToolName)
			}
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
		APITools:     apiTools,
		Orchestrator: mainAgent,
		A2ADirectory: directory,
		RAGPipeline:  ragPipeline,
	}
}

// ragEmbedderAdapter 把 RAG 的 Embedding 适配成 skill.Embedder（[]float32 -> []float64）。
type ragEmbedderAdapter struct {
	e *rag.Embedder
}

func (a ragEmbedderAdapter) Embed(ctx context.Context, text string) ([]float64, error) {
	v, err := a.e.EmbedQuery(ctx, text)
	if err != nil {
		return nil, err
	}
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = float64(x)
	}
	return out, nil
}

// initRAGPipeline 初始化RAG知识库管线
func initRAGPipeline(c config.Config) (*rag.Pipeline, *rag.Embedder) {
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

	return pipeline, embedder
}

// queryCourses 课程查询：优先走 Search RPC(查ID) + Course RPC(查详情)，失败降级查库
// dial 创建 RPC 客户端，并注入 user-info/request-id 透传拦截器
func dial(target string) (zrpc.Client, error) {
	return zrpc.NewClient(
		zrpc.RpcClientConf{Target: target, NonBlock: true},
		zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor),
	)
}
