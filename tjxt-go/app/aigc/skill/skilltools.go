package skill

import (
	"context"
	"fmt"
	"strings"

	"tjxt/app/aigc/apitools"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// SkillAdminTools 技能管理工具：列出/从 URL 下载安装到本地（按需再 load）。
func SkillAdminTools(m *Manager) []tool.BaseTool {
	return []tool.BaseTool{
		&apitools.FuncTool{
			Name: "list_skills",
			Desc: "列出本地已安装的技能（名称+描述）。",
			Run: func(ctx context.Context, args map[string]any) (any, error) {
				skills := m.List()
				out := make([]map[string]string, 0, len(skills))
				for _, s := range skills {
					out = append(out, map[string]string{
						"name": s.Name, "description": s.Description,
						"scripts": strings.Join(s.Scripts, ","),
					})
				}
				return map[string]any{"total": len(out), "skills": out}, nil
			},
		},
		&apitools.FuncTool{
			Name: "install_skill",
			Desc: "从 URL 下载 SKILL.md 并安装到本地技能目录，安装后可用 load_skill 按需加载。",
			Params: map[string]*schema.ParameterInfo{
				"url": {Type: schema.String, Desc: "技能 .md 文件地址", Required: true},
			},
			Run: func(ctx context.Context, args map[string]any) (any, error) {
				url, _ := args["url"].(string)
				s, err := m.InstallFromURL(ctx, url)
				if err != nil {
					return nil, err
				}
				return map[string]any{"name": s.Name, "description": s.Description, "source": s.Source}, nil
			},
		},
	}
}

// SkillTools 暴露为 eino 工具：让 Agent 按需「挑选/加载」技能，而不是把所有技能塞进提示词。
func SkillTools(m *Manager) []tool.BaseTool {
	return []tool.BaseTool{
		&apitools.FuncTool{
			Name: "find_skill",
			Desc: "根据用户问题语义挑选最相关的技能（LLM判断→余弦语义→规则），返回技能指导内容。",
			Params: map[string]*schema.ParameterInfo{
				"question": {Type: schema.String, Desc: "用户问题或要做的事", Required: true},
			},
			Run: func(ctx context.Context, args map[string]any) (any, error) {
				q, _ := args["question"].(string)
				content := m.GetRelevantContentCtx(ctx, q)
				if content == "" {
					return map[string]any{"matched": false, "message": "没有匹配到合适的技能，可基于通用能力处理。"}, nil
				}
				return map[string]any{"matched": true, "content": content}, nil
			},
		},
		&apitools.FuncTool{
			Name: "load_skill",
			Desc: "按名称加载技能完整说明（SKILL.md）。可先调用 find_skill 找到名称。",
			Params: map[string]*schema.ParameterInfo{
				"name": {Type: schema.String, Desc: "技能名称", Required: true},
			},
			Run: func(ctx context.Context, args map[string]any) (any, error) {
				name, _ := args["name"].(string)
				s, ok := m.Get(name)
				if !ok {
					return nil, fmt.Errorf("技能不存在: %s", name)
				}
				return map[string]any{
					"name": s.Name, "description": s.Description, "content": s.Content,
					"dirPath": s.DirPath, "files": s.Files, "scripts": s.Scripts,
					"hint": "如需运行脚本，用 run_skill_script(path=\"scripts/xxx\")；读写文件用 skill_read_file/skill_write_file，路径为技能目录内相对路径。",
				}, nil
			},
		},
	}
}
