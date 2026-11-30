package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/aigc/a2a"
	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/api/internal/handler"
	"tjxt/app/aigc/api/internal/svc"
	"tjxt/app/aigc/model"
	"tjxt/common/core/response"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/aigc/api/etc/aigc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	chatHandler := handler.NewChatHandler(ctx)

	// 注册路由
	server.AddRoutes([]rest.Route{
		// ===== AI对话接口 =====
		{
			Method:  http.MethodPost,
			Path:    "/chat/text",
			Handler: chatHandler.Chat,
		},
		{
			Method:  http.MethodPost,
			Path:    "/chat/stream",
			Handler: chatHandler.ChatStream,
		},
		// ===== 会话管理接口 =====
		{
			Method:  http.MethodGet,
			Path:    "/session/list",
			Handler: chatHandler.SessionList,
		},
		{
			Method:  http.MethodGet,
			Path:    "/session/:id/history",
			Handler: chatHandler.ChatHistory,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/session/:id",
			Handler: chatHandler.DeleteSession,
		},
		// ===== 热门问题 =====
		{
			Method:  http.MethodGet,
			Path:    "/hot-questions",
			Handler: getHotQuestions(ctx),
		},
		// ===== 订单（AI助手购买流程） =====
		{
			Method:  http.MethodPost,
			Path:    "/order/create",
			Handler: chatHandler.CreateOrder,
		},
		// ===== Skill/MCP 扩展能力管理 =====
		{
			Method:  http.MethodGet,
			Path:    "/skills",
			Handler: chatHandler.SkillList,
		},
		{
			Method:  http.MethodPost,
			Path:    "/skill/install",
			Handler: chatHandler.InstallSkill,
		},
		{
			Method:  http.MethodPost,
			Path:    "/mcp/add",
			Handler: chatHandler.AddMCP,
		},
		// ===== A2A 多智能体（对齐 SmartVoyage 架构） =====
		{
			Method:  http.MethodPost,
			Path:    "/a2a/chat",
			Handler: a2a.Chat(ctx.A2A),
		},
		{
			Method:  http.MethodPost,
			Path:    "/a2a/chat/stream",
			Handler: a2a.StreamChat(ctx.A2A),
		},
		{
			Method:  http.MethodPost,
			Path:    "/a2a/plan",
			Handler: a2a.PlanExecute(ctx.A2A),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/audit",
			Handler: a2a.AuditHandler(ctx.A2A),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/metrics",
			Handler: a2a.MetricsHandler(ctx.A2A),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/agents",
			Handler: a2a.ListAgents(ctx.A2A),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/agents/:name/card",
			Handler: a2a.AgentCardHandler(ctx.A2A),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/agents/:name/tools",
			Handler: a2a.ToolsHandler(ctx.A2A),
		},
		{
			Method:  http.MethodPost,
			Path:    "/a2a/agents/:name/invoke",
			Handler: a2a.InvokeAgent(ctx.A2A),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/.well-known/agent-card.json",
			Handler: a2a.WellKnown(ctx.A2A),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/session/:id",
			Handler: a2a.SessionHandler(ctx.A2A),
		},
		{
			Method:  http.MethodPost,
			Path:    "/a2a/mcp",
			Handler: a2a.MCPHandler(ctx.A2A),
		},
	})

	fmt.Printf("AIGC服务启动在端口 %d (Eino + DashScope + Agent)\n", c.Port)

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/aigc"},
		})
	}

	server.Start()
}

// getHotQuestions 获取热门问题
func getHotQuestions(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.OkWithData(w, r, model.DefaultHotQuestions)
	}
}
