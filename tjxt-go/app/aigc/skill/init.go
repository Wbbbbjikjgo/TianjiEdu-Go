package skill

import (
	"context"
	"encoding/json"

	pbCourse "tjxt/rpc/course"
	pbLearning "tjxt/rpc/learning"
	pbSearch "tjxt/rpc/search"
	pbTrade "tjxt/rpc/trade"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// Init 初始化整个 Skill + MCP + Tool 系统
func Init(
	db *gorm.DB,
	searchRpc pbSearch.SearchServiceClient,
	courseRpc pbCourse.CourseServiceClient,
	tradeRpc pbTrade.TradeServiceClient,
	userRpc pbUser.UserServiceClient,
	learningRpc pbLearning.LearningServiceClient,
	mcpConfigs map[string]string,
	skillDataDir string,
) {
	// 1. 初始化 Skill 管理器（目录结构）
	InitManager(skillDataDir)

	// 2. 初始化内部工具注册表（优先走 RPC，未配置时查库）
	InitToolRegistry(db, searchRpc, courseRpc, tradeRpc, userRpc, learningRpc)

	// 3. 初始化 MCP 注册表（外部工具服务器）
	registry := InitMCPRegistry()

	// 启动配置中的 MCP 服务器
	// 配置格式: {"name": "{\"command\":\"npx\",\"args\":[\"-y\",\"@pkg/name\"]}"}
	ctx := context.Background()
	for name, configStr := range mcpConfigs {
		var config MCPServerConfig
		if err := json.Unmarshal([]byte(configStr), &config); err != nil {
			logx.Errorf("[MCP] %s 配置解析失败: %v", name, err)
			continue
		}
		_, err := registry.AddServer(ctx, name, config)
		if err != nil {
			logx.Infof("[MCP] %s 启动失败，稍后可重试: %v", name, err)
		}
	}

	logx.Infof("[Skill+MCP] 初始化完成: %d个技能, %d个内部工具, %d个MCP服务器",
		len(GetManager().List()), len(GetToolRegistry().ListTools()), len(registry.ListServers()))
}
