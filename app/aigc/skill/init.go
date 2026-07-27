package skill

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// Init 初始化整个 Skill + MCP + Tool 系统
func Init(db *gorm.DB, mcpEndpoints map[string]string, skillDataDir string) {
	// 1. 初始化 Skill 管理器（.md 指令文件）
	InitManager(skillDataDir)

	// 2. 初始化内部工具注册表（后端接口调用）
	InitToolRegistry(db)

	// 3. 初始化 MCP 注册表（外部工具服务器）
	registry := InitMCPRegistry()

	// 连接配置中的 MCP 服务器
	ctx := context.Background()
	for name, endpoint := range mcpEndpoints {
		_, err := registry.AddServer(ctx, name, endpoint)
		if err != nil {
			logx.Infof("[MCP] %s 连接失败，稍后可重试: %v", name, err)
		}
	}

	logx.Infof("[Skill+MCP] 初始化完成: %d个技能文件, %d个内部工具, %d个MCP服务器",
		len(GetManager().List()), len(GetToolRegistry().ListTools()), len(registry.ListServers()))
}
