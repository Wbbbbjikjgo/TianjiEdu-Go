package skill

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// SkillAdminTools 技能管理工具：列出/从 URL 下载安装到本地（按需再 load）。
func SkillAdminTools(m *Manager) []tool.BaseTool {
	return []tool.BaseTool{
		&skillFuncTool{
			name: "list_skills",
			desc: "列出本地已安装的技能（名称+描述）。",
			run: func(ctx context.Context, args map[string]any) (any, error) {
				skills := m.List()
				out := make([]map[string]string, 0, len(skills))
				for _, s := range skills {
					out = append(out, map[string]string{"name": s.Name, "description": s.Description})
				}
				return map[string]any{"total": len(out), "skills": out}, nil
			},
		},
		&skillFuncTool{
			name: "install_skill",
			desc: "从 URL 下载 SKILL.md 并安装到本地技能目录，安装后可用 load_skill 按需加载。",
			params: map[string]*schema.ParameterInfo{
				"url": {Type: schema.String, Desc: "技能 .md 文件地址", Required: true},
			},
			run: func(ctx context.Context, args map[string]any) (any, error) {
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
		&skillFuncTool{
			name: "find_skill",
			desc: "根据用户问题语义挑选最相关的技能（LLM判断→余弦语义→规则），返回技能指导内容。",
			params: map[string]*schema.ParameterInfo{
				"question": {Type: schema.String, Desc: "用户问题或要做的事", Required: true},
			},
			run: func(ctx context.Context, args map[string]any) (any, error) {
				q, _ := args["question"].(string)
				content := m.GetRelevantContentCtx(ctx, q)
				if content == "" {
					return map[string]any{"matched": false, "message": "没有匹配到合适的技能，可基于通用能力处理。"}, nil
				}
				return map[string]any{"matched": true, "content": content}, nil
			},
		},
		&skillFuncTool{
			name: "load_skill",
			desc: "按名称加载技能完整说明（SKILL.md）。可先调用 find_skill 找到名称。",
			params: map[string]*schema.ParameterInfo{
				"name": {Type: schema.String, Desc: "技能名称", Required: true},
			},
			run: func(ctx context.Context, args map[string]any) (any, error) {
				name, _ := args["name"].(string)
				s, ok := m.Get(name)
				if !ok {
					return nil, fmt.Errorf("技能不存在: %s", name)
				}
				return map[string]any{"name": s.Name, "description": s.Description, "content": s.Content, "files": s.Files}, nil
			},
		},
	}
}

type skillFuncTool struct {
	name   string
	desc   string
	params map[string]*schema.ParameterInfo
	run    func(ctx context.Context, args map[string]any) (any, error)
}

func (t *skillFuncTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	info := &schema.ToolInfo{Name: t.name, Desc: t.desc}
	if len(t.params) > 0 {
		info.ParamsOneOf = schema.NewParamsOneOfByParams(t.params)
	}
	return info, nil
}

func (t *skillFuncTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	args := map[string]any{}
	if argumentsInJSON != "" {
		if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
			return "", err
		}
	}
	res, err := t.run(ctx, args)
	if err != nil {
		return "", err
	}
	switch v := res.(type) {
	case string:
		return v, nil
	default:
		b, _ := json.Marshal(v)
		return string(b), nil
	}
}
