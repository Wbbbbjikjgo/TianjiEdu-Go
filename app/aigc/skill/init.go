package skill

import (
	"context"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

// InitSkills 初始化并注册所有内置技能 + MCP外部技能
func InitSkills(db *gorm.DB, mcpEndpoints map[string]string) {
	registry := Global()

	// ===== 注册内置技能 =====
	registry.Register(NewCourseSearchSkill(db))
	registry.Register(NewOrderQuerySkill(db))
	registry.Register(NewUserInfoSkill(db))
	registry.Register(NewLearningStatsSkill(db))
	registry.Register(NewSystemStatusSkill())

	logx.Infof("[Skill] 已注册 %d 个内置技能", len(registry.All()))

	// ===== 注册MCP外部技能 =====
	for name, endpoint := range mcpEndpoints {
		client := NewMCPClient(name, endpoint)

		// 尝试连接并获取工具列表
		ctx := context.Background()
		tools, err := client.ListTools(ctx)
		if err != nil {
			logx.Infof("[MCP] %s 连接失败(%s)，跳过: %v", name, endpoint, err)
			continue
		}

		// 将MCP服务器的每个工具注册为一个Skill
		for _, t := range tools {
			mcpSkill := NewMCPSkill(
				fmt.Sprintf("mcp_%s_%s", name, t.Name),
				t.Description,
				"MCPAgent",
				fmt.Sprintf("MCP://%s/%s", name, t.Name),
				extractKeywords(t.Description),
				client,
				t.Name,
			)
			registry.Register(mcpSkill)
			logx.Infof("[MCP] 注册外部技能: %s (%s)", mcpSkill.Name(), t.Description)
		}
	}

	logx.Infof("[Skill] 技能注册完成，共 %d 个技能可用", len(registry.All()))
}

// extractKeywords 从描述中提取关键词（简单实现）
func extractKeywords(desc string) []string {
	// MCP工具的关键词从描述中提取，这里简化处理
	if desc == "" {
		return []string{}
	}
	// 取前几个有意义的词作为关键词
	keywords := []string{}
	words := []string{"搜索", "查询", "天气", "翻译", "计算", "新闻", "图片", "文件", "邮件", "日历"}
	for _, w := range words {
		if containsIgnoreCase(desc, w) {
			keywords = append(keywords, w)
		}
	}
	return keywords
}
