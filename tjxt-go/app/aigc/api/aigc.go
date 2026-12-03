package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/api/internal/handler"
	"tjxt/app/aigc/api/internal/svc"
	"tjxt/app/aigc/model"
	"tjxt/app/aigc/orchestrator"
	"tjxt/app/aigc/skill"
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
	if reg := skill.GetMCPRegistry(); reg != nil {
		defer reg.StopAll()
	}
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
		// ===== 模块 Agent 清单（每个后端模块 = 一个 Agent，含提示词与工具）=====
		{
			Method:  http.MethodGet,
			Path:    "/agents",
			Handler: orchestrator.ModuleAgents(ctx.Orchestrator),
		},
		// ===== 最小前端演示页（含补槽弹窗 + resume）=====
		{
			Method:  http.MethodGet,
			Path:    "/demo",
			Handler: orchestrator.DemoPage(),
		},
		// ===== 真实 A2A 编排：主 Agent 发现并调用远程 Agent =====
		{
			Method:  http.MethodPost,
			Path:    "/a2a/orchestrate",
			Handler: orchestrator.Chat(ctx.Orchestrator),
		},
		{
			Method:  http.MethodPost,
			Path:    "/a2a/orchestrate/stream",
			Handler: orchestrator.Stream(ctx.Orchestrator),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/registry/agents",
			Handler: orchestrator.Agents(ctx.A2ADirectory),
		},
		{
			Method:  http.MethodGet,
			Path:    "/a2a/registry/agents/:name/card",
			Handler: orchestrator.Card(ctx.A2ADirectory),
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
