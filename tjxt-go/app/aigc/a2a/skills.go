package a2a

import (
	"context"
	"fmt"

	a2askill "tjxt/app/aigc/skill"
)

// buildSkillAgent 技能模块 Agent：技能列表 / 按需加载 / 同步 / 安装（借鉴 ERP-AGENT skills）
func buildSkillAgent(reg *Registry, url string) {
	mgr := a2askill.GetManager()
	if mgr == nil {
		return
	}
	a := NewAgent("SkillAgent", "技能模块：技能清单、按需加载、磁盘同步、URL 安装", "1.0.0")

	a.Register(&ToolSpec{
		Name:        "list_skills",
		Description: "列出已安装的技能（.md 指令文档）",
		Tags:        []string{"skill"},
		Risk:        "read",
	}, func(ctx context.Context, p map[string]any) (any, error) {
		return mgr.List(), nil
	})

	a.Register(&ToolSpec{
		Name:        "load_skill",
		Description: "按名称加载技能完整说明（SKILL.md）",
		Tags:        []string{"skill"},
		Risk:        "read",
		Required:    []string{"name"},
		Parameters:  map[string]any{"name": map[string]any{"type": "string", "description": "技能名称"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		name := pStr(p, "name")
		s, ok := mgr.Get(name)
		if !ok {
			return nil, fmt.Errorf("技能不存在: %s（可用：请先调用 list_skills）", name)
		}
		return map[string]any{"name": s.Name, "description": s.Description, "content": s.Content, "files": s.Files}, nil
	})

	a.Register(&ToolSpec{
		Name:        "sync_skills",
		Description: "从磁盘重新同步技能（刷新技能清单）",
		Tags:        []string{"skill", "sync"},
		Risk:        "read",
	}, func(ctx context.Context, p map[string]any) (any, error) {
		count := mgr.Reload()
		return map[string]any{"count": count, "skills": mgr.List()}, nil
	})

	a.Register(&ToolSpec{
		Name:        "install_skill",
		Description: "从 URL 安装技能（下载 .md 并创建技能目录）",
		Tags:        []string{"skill"},
		Risk:        "write",
		Required:    []string{"url"},
		Parameters:  map[string]any{"url": map[string]any{"type": "string", "description": "技能 .md 的 URL"}},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		s, err := mgr.InstallFromURL(ctx, pStr(p, "url"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"name": s.Name, "description": s.Description, "source": s.Source}, nil
	})

	reg.Register("skill", a, url)
}
