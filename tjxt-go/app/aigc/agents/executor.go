package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/core"
	"tjxt/app/aigc/mcp_servers"
	a2askill "tjxt/app/aigc/skill"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
	"github.com/zeromicro/go-zero/core/logx"
)

// Executor A2A Agent 执行器：用 eino ReAct 调用本模块 MCP 工具（+ 外部 MCP 工具）。
// 工具通过 MCP 协议（core.ToolClient / skill.MCPRegistry）获取，不再手写 JSON 规划。
type Executor struct {
	client       core.ToolClient
	chatModel    model.ToolCallingChatModel
	systemPrompt string

	once  sync.Once
	agent *react.Agent
}

func NewExecutor(client core.ToolClient, chatModel model.ToolCallingChatModel, systemPrompt string) *Executor {
	return &Executor{client: client, chatModel: chatModel, systemPrompt: systemPrompt}
}

// Run 处理一段文本，返回最终回答；userID 为当前登录用户（0 表示匿名）。
func (e *Executor) Run(ctx context.Context, text string, userID int64) string {
	if e.chatModel == nil {
		return "Agent 大模型未配置"
	}
	e.once.Do(func() { e.build(ctx) })
	if e.agent == nil {
		return e.answer(ctx, text)
	}
	// 主编排确认敏感操作后据文本标记放行
	if hasConfirmMarker(text) {
		ctx = apitools.WithConfirmed(ctx, true)
	}
	ctx = mcp_servers.WithUserID(ctx, userID)
	resp, err := e.agent.Generate(ctx, []*schema.Message{schema.UserMessage(text)})
	if err != nil || resp == nil {
		if err != nil {
			return "执行失败：" + err.Error()
		}
		return "Agent 暂时不可用，请稍后重试。"
	}
	return resp.Content
}

func (e *Executor) build(ctx context.Context) {
	tools, err := e.client.ListTools(ctx)
	if err != nil {
		logx.Errorf("[A2A] 获取 MCP 工具失败: %v", err)
		return
	}
	base := make([]tool.BaseTool, 0, len(tools))
	for _, t := range tools {
		base = append(base, &mcpToolAdapter{client: e.client, tool: t})
	}
	// 外部 MCP 工具（skill.MCPRegistry 已桥接成 eino 工具）
	if reg := a2askill.GetMCPRegistry(); reg != nil {
		base = append(base, reg.EinoTools()...)
	}
	if len(base) == 0 {
		logx.Errorf("[A2A] 没有可用 MCP 工具")
		return
	}
	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: e.chatModel,
		ToolsConfig:      compose.ToolsNodeConfig{Tools: base},
		MaxStep:          8,
		MessageModifier:  react.NewPersonaModifier(e.persona()),
		GraphName:        "A2AExecutorAgent",
	})
	if err != nil {
		logx.Errorf("[A2A] 构建 ReAct Agent 失败: %v", err)
		return
	}
	e.agent = agent
}

func (e *Executor) persona() string {
	p := e.systemPrompt
	if p == "" {
		p = "你是天机学堂智能助教，请用简洁中文回答。"
	}
	return p + `
规则：
1) 必须调用工具获取真实数据，禁止编造。
2) 根据每次工具返回决定下一步，不要一次性盲调。
3) 写操作（下单/退款/发短信等）属于敏感操作，需用户确认。
4) 参数不足时明确说明缺哪些字段。`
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

// mcpToolAdapter 把 MCP 工具包装为 eino InvokableTool。
type mcpToolAdapter struct {
	client core.ToolClient
	tool   core.MCPTool
}

func (a *mcpToolAdapter) Info(ctx context.Context) (*schema.ToolInfo, error) {
	info := &schema.ToolInfo{Name: a.tool.Name, Desc: a.tool.Description}
	if len(a.tool.InputSchema) > 0 {
		if raw, err := json.Marshal(a.tool.InputSchema); err == nil {
			var js jsonschema.Schema
			if json.Unmarshal(raw, &js) == nil {
				info.ParamsOneOf = schema.NewParamsOneOfByJSONSchema(&js)
			}
		}
	}
	return info, nil
}

func (a *mcpToolAdapter) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	args := map[string]any{}
	if argumentsInJSON != "" {
		if err := json.Unmarshal([]byte(argumentsInJSON), &args); err != nil {
			return "", fmt.Errorf("参数解析失败: %w", err)
		}
	}
	if apitools.ConfirmedFrom(ctx) {
		if _, ok := args["confirm"]; !ok {
			args["confirm"] = true
		}
	}
	res, err := a.client.CallTool(ctx, a.tool.Name, args)
	if err != nil {
		return "", err
	}
	if m, ok := res.(map[string]any); ok {
		if _, ok := m["__interrupt"]; ok {
			if msg, _ := m["message"].(string); strings.TrimSpace(msg) != "" {
				return msg, nil
			}
			return "该操作需要补充信息或确认。", nil
		}
	}
	if s, ok := res.(string); ok {
		return s, nil
	}
	b, _ := json.Marshal(res)
	return string(b), nil
}

// hasConfirmMarker 主编排在用户明确确认敏感操作时追加的标记
func hasConfirmMarker(text string) bool {
	return strings.Contains(text, "[用户已确认该操作")
}
