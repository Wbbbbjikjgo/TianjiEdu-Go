package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"tjxt/app/aigc/a2a"
	a2askill "tjxt/app/aigc/skill"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Executor A2A Agent 执行器：LLM 自主选择工具（原生 RPC 工具 + 真实 MCP 工具）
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
	nativeCatalog := buildCatalog(e.agent.Specs())
	mcpCatalog, mcpCount := buildMCPCatalog()

	hint := ""
	if mcpCount > 0 {
		hint = "\n可调用外部 MCP 工具时，skill 用 \"服务器:工具名\" 形式（见上方 MCP 列表）。"
	}
	planPrompt := fmt.Sprintf(`你是天机学堂「%s」的能力执行规划器。
原生工具：
%s
外部 MCP 工具：
%s
用户请求：%s

请只返回 JSON：
{"action":"call","skill":"工具名","params":{...}}
或不需要工具时：
{"action":"answer"}
规则：只能使用上面列出的工具；参数名匹配 schema。%s`, e.agent.Description(), nativeCatalog, mcpCatalog, text, hint)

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

	// 外部 MCP 工具：skill = "server:tool"
	if strings.Contains(plan.Skill, ":") {
		return e.runMCP(ctx, text, plan.Skill, plan.Params)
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

func (e *Executor) runMCP(ctx context.Context, text, skill string, params map[string]any) string {
	reg := a2askill.GetMCPRegistry()
	if reg == nil {
		return "未配置 MCP 工具服务器。"
	}
	parts := strings.SplitN(skill, ":", 2)
	if len(parts) != 2 {
		return "MCP 工具名格式错误（应为 server:tool）。"
	}
	if params == nil {
		params = map[string]any{}
	}
	result, err := reg.CallTool(ctx, parts[0], parts[1], params)
	if err != nil {
		return "MCP 工具调用失败：" + err.Error()
	}
	data, _ := json.Marshal(result)
	return e.answer(ctx, fmt.Sprintf("MCP 工具「%s」返回结果：\n%s\n请据此用简洁中文回答用户原问题：%s", skill, string(data), text))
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
		return "无\n"
	}
	return sb.String()
}

func buildMCPCatalog() (string, int) {
	reg := a2askill.GetMCPRegistry()
	if reg == nil {
		return "无\n", 0
	}
	tools := reg.GetAllTools()
	if len(tools) == 0 {
		return "无\n", 0
	}
	var sb strings.Builder
	for _, t := range tools {
		schemaJSON, _ := json.Marshal(t.InputSchema)
		sb.WriteString(fmt.Sprintf("- %s:%s: %s inputSchema=%s\n", t.Server, t.Name, t.Description, string(schemaJSON)))
	}
	return sb.String(), len(tools)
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
