package orchestrator

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"tjxt/app/aigc/skill"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// skillAgentTool 是专门的「技能 Agent」：
//   - 按语义挑选技能（find_skill，内部 LLM→余弦→规则）
//   - 从 URL 下载技能到本地（install_skill）
//   - 按需加载完整 SKILL.md（load_skill）
//   - 列出本地技能（list_skills）
//
// 主 Agent 只在需要时调用它，不会把所有技能内容塞进提示词。
type skillAgentTool struct {
	skills *skill.Manager
	cm     model.ToolCallingChatModel

	once  sync.Once
	agent *react.Agent
}

func newSkillAgentTool(m *skill.Manager, cm model.ToolCallingChatModel) *skillAgentTool {
	return &skillAgentTool{skills: m, cm: cm}
}

func (t *skillAgentTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "skill_agent",
		Desc: "技能 Agent：根据任务挑选相关技能、按需加载 SKILL.md、从 URL 下载技能到本地。把要做的事作为 instruction 传入；它会按需加载，避免把所有技能塞进上下文。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"instruction": {Type: schema.String, Desc: "需要技能支持的任务描述", Required: true},
		}),
	}, nil
}

func (t *skillAgentTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	instruction := extractInstruction(argumentsInJSON)
	if strings.TrimSpace(instruction) == "" {
		return "", fmt.Errorf("缺少 instruction")
	}
	t.once.Do(func() { t.build(ctx) })
	if t.agent == nil {
		// 兜底：直接按需挑选并返回内容
		if content := t.skills.GetRelevantContentCtx(ctx, instruction); content != "" {
			return content, nil
		}
		return "没有匹配到合适的技能，可按通用能力处理。", nil
	}
	resp, err := t.agent.Generate(ctx, []*schema.Message{schema.UserMessage(instruction)})
	if err != nil || resp == nil {
		return "", fmt.Errorf("技能 Agent 执行失败: %w", err)
	}
	return resp.Content, nil
}

func (t *skillAgentTool) build(ctx context.Context) {
	if t.cm == nil {
		return
	}
	tools := append(skill.SkillTools(t.skills), skill.SkillAdminTools(t.skills)...)
	persona := `你是天机学堂的「技能 Agent（SkillAgent）」。
能力：
- find_skill：按用户任务语义挑选最相关的技能（LLM→余弦→规则）
- load_skill：按名称加载完整 SKILL.md（按需，不要一次性输出全部技能）
- install_skill：把技能从 URL 下载到本地技能目录
- list_skills：列出本地已有技能
规则：只加载当前任务真正需要的技能；技能只是指导文档，业务数据仍要调用业务工具获取。`
	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: t.cm,
		ToolsConfig:      compose.ToolsNodeConfig{Tools: tools},
		MaxStep:          6,
		MessageModifier:  react.NewPersonaModifier(persona),
		GraphName:        "TianjiSkillAgent",
	})
	if err != nil {
		return
	}
	t.agent = agent
}
