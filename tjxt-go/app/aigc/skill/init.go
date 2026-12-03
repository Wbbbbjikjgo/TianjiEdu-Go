package skill

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/zeromicro/go-zero/core/logx"
)

// Init 初始化 Skill（按需加载）+ 外部 MCP 工具系统。
// 注意：后端各模块自己的 HTTP API 不在这里定义，而是由 apitools 统一封装成 eino 工具。
func Init(chatModel model.ToolCallingChatModel, mcpConfigs map[string]MCPServerConfig, skillDataDir string) {
	// 1. 技能管理器（目录结构），并注入 LLM 用于「优先由 LLM 挑选技能」
	mgr := InitManager(skillDataDir)
	if chatModel != nil {
		mgr.SetChatModel(chatModel)
	}

	// 2. 外部 MCP 工具服务器（来自 mcpmarket 等，标准 stdio 协议）
	// 后台加载：npx/uvx 首次下载可能较慢，不阻塞服务启动；就绪后自动可被 Agent 使用。
	registry := InitMCPRegistry()
	go registry.LoadConfigs(context.Background(), mcpConfigs)

	logx.Infof("[Skill+MCP] 初始化完成: %d 个技能，%d 个外部 MCP 服务器后台加载中",
		len(mgr.List()), len(mcpConfigs))
}
