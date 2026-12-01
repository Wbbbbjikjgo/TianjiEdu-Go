package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"tjxt/app/aigc/core"
	a2askill "tjxt/app/aigc/skill"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Executor A2A Agent 执行器：LLM 通过 MCP 协议获取并调用工具（本模块 MCP + 外部 MCP）
type Executor struct {
	client       core.ToolClient
	chatModel    model.ToolCallingChatModel
	systemPrompt string
}

func NewExecutor(client core.ToolClient, chatModel model.ToolCallingChatModel, systemPrompt string) *Executor {
	return &Executor{client: client, chatModel: chatModel, systemPrompt: systemPrompt}
}

// Run 处理一段文本，返回最终回答
func (e *Executor) Run(ctx context.Context, text string) string {
	if e.chatModel == nil {
		return "Agent 大模型未配置"
	}
	tools, _ := e.client.ListTools(ctx)
	moduleCatalog := buildToolCatalog(tools)
	extCatalog, extCount := buildExternalMCPCatalog()

	hint := ""
	if extCount > 0 {
		hint = "\n外部 MCP 工具的 skill 用 \"服务器:工具名\"，见上方外部 MCP 列表。"
	}
	planPrompt := fmt.Sprintf(`你是天机学堂「%s」的能力执行规划器。
本模块 MCP 工具：
%s
外部 MCP 工具：
%s
用户请求：%s

请只返回 JSON：
{"action":"call","skill":"工具名","params":{...}}
或不需要工具时：
{"action":"answer"}
规则：只能使用上面列出的工具；参数名匹配 schema。%s`, e.moduleName(tools), moduleCatalog, extCatalog, text, hint)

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

	// 外部 MCP：skill = "server:tool"
	if strings.Contains(plan.Skill, ":") {
		return e.runExternalMCP(ctx, text, plan.Skill, plan.Params)
	}

	// 本模块 MCP 工具
	res, err := e.client.CallTool(ctx, plan.Skill, plan.Params)
	if err != nil {
		return "执行失败：" + err.Error()
	}
	if m, ok := res.(map[string]any); ok {
		if _, ok := m["__interrupt"]; ok {
			if msg, _ := m["message"].(string); strings.TrimSpace(msg) != "" {
				return msg
			}
			return "该操作需要补充信息或确认。"
		}
	}
	data, _ := json.Marshal(res)
	return e.answer(ctx, fmt.Sprintf("MCP 工具「%s」返回结果：\n%s\n请据此用简洁中文回答用户原问题：%s", plan.Skill, string(data), text))
}

func (e *Executor) moduleName(tools []core.MCPTool) string {
	if len(tools) > 0 {
		return tools[0].Server
	}
	return "agent"
}

func (e *Executor) runExternalMCP(ctx context.Context, text, skill string, params map[string]any) string {
	reg := a2askill.GetMCPRegistry()
	if reg == nil {
		return "未配置外部 MCP 工具服务器。"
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
	return e.answer(ctx, fmt.Sprintf("外部 MCP 工具「%s」返回结果：\n%s\n请据此用简洁中文回答用户原问题：%s", skill, string(data), text))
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

func buildToolCatalog(tools []core.MCPTool) string {
	var sb strings.Builder
	for _, t := range tools {
		sb.WriteString(fmt.Sprintf("- %s: %s（inputSchema=%v）\n", t.Name, t.Description, t.InputSchema))
	}
	if sb.Len() == 0 {
		return "无\n"
	}
	return sb.String()
}

func buildExternalMCPCatalog() (string, int) {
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
