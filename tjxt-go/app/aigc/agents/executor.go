package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"tjxt/app/aigc/a2a"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Executor A2A Agent 执行器：LLM 自主选择本 Agent 的工具完成请求（对齐 base_executor.py）
type Executor struct {
	agent        *a2a.BaseAgent
	chatModel    model.ToolCallingChatModel
	systemPrompt string
}

func NewExecutor(agent *a2a.BaseAgent, chatModel model.ToolCallingChatModel, systemPrompt string) *Executor {
	return &Executor{agent: agent, chatModel: chatModel, systemPrompt: systemPrompt}
}

// Run 处理一段文本，返回最终回答
func (e *Executor) Run(ctx context.Context, text string) string {
	if e.chatModel == nil {
		return "Agent 大模型未配置"
	}
	specs := e.agent.Specs()

	catalog := buildCatalog(specs)
	planPrompt := fmt.Sprintf(`你是天机学堂「%s」的能力执行规划器。
可用工具：
%s
用户请求：%s

请只返回 JSON：
{"action":"call","skill":"工具名","params":{...}}
或不需要工具时：
{"action":"answer"}

规则：只能使用上面列出的工具；参数名必须匹配。
注意：是否需要确认由系统判断，你只负责选择工具与参数。`, e.agent.Description(), catalog, text)

	planResp, err := e.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个只输出 JSON 的工具规划器。"),
		schema.UserMessage(planPrompt),
	})
	if err != nil || planResp == nil {
		return e.answer(ctx, text)
	}
	var plan struct {
		Action string         `json:"action"`
		Skill  string         `json:"skill"`
		Params map[string]any `json:"params"`
	}
	if !parseJSON(planResp.Content, &plan) || plan.Action != "call" || plan.Skill == "" {
		return e.answer(ctx, text)
	}

	confirm := strings.Contains(text, "确认") || strings.Contains(text, "确定")
	res := e.agent.HandleTask(ctx, a2a.Task{Skill: plan.Skill, Parameters: plan.Params, Confirm: confirm})
	if res.NeedConfirm {
		if res.Message != "" {
			return res.Message
		}
		return "该操作需要确认后才能执行（回复“确认”）。"
	}
	if len(res.MissingSlots) > 0 {
		if res.Message != "" {
			return res.Message
		}
		return "缺少参数，请补充。"
	}
	if !res.Success {
		if res.Message != "" {
			return res.Message
		}
		if res.Error != "" {
			return "执行失败：" + res.Error
		}
		return "执行失败，请稍后重试。"
	}

	data, _ := json.Marshal(res.Data)
	return e.answer(ctx, fmt.Sprintf("工具「%s」返回结果：\n%s\n请据此用简洁中文回答用户原问题：%s", plan.Skill, string(data), text))
}

func (e *Executor) answer(ctx context.Context, user string) string {
	prompt := e.systemPrompt
	if prompt == "" {
		prompt = "你是天机学堂智能助教，请用简洁中文回答。"
	}
	resp, err := e.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(prompt),
		schema.UserMessage(user),
	})
	if err != nil || resp == nil || strings.TrimSpace(resp.Content) == "" {
		return "Agent 暂时不可用，请稍后重试。"
	}
	return resp.Content
}

func buildCatalog(specs map[string]*a2a.ToolSpec) string {
	var sb strings.Builder
	for _, spec := range specs {
		sb.WriteString(fmt.Sprintf("- %s: %s（必填: %v）\n", spec.Name, spec.Description, spec.Required))
	}
	if sb.Len() == 0 {
		return "无可用工具\n"
	}
	return sb.String()
}

func parseJSON(content string, out any) bool {
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "```") {
		parts := strings.Split(content, "```")
		if len(parts) >= 2 {
			content = parts[1]
		}
		if strings.HasPrefix(strings.TrimSpace(content), "json") {
			content = strings.TrimSpace(content)[4:]
		}
	}
	start, end := strings.Index(content, "{"), strings.LastIndex(content, "}")
	if start < 0 || end <= start {
		return false
	}
	return json.Unmarshal([]byte(content[start:end+1]), out) == nil
}
