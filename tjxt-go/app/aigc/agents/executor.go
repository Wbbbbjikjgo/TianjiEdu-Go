package agents

import (
	"context"
	"strings"
	"sync"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/moduleagents"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/zeromicro/go-zero/core/logx"
)

// Executor A2A Agent 执行器：直接复用 moduleagents.BuildReact。
// 工具就是该模块的全部 HTTP API（apitools），不再经过 ToolSpec → MCP → InProcessClient 的多层包装。
type Executor struct {
	def       moduleagents.Definition
	reg       *apitools.Registry
	chatModel model.ToolCallingChatModel

	once  sync.Once
	agent *react.Agent
}

func NewExecutor(def moduleagents.Definition, reg *apitools.Registry, chatModel model.ToolCallingChatModel) *Executor {
	return &Executor{def: def, reg: reg, chatModel: chatModel}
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
	ctx = apitools.WithIdentity(ctx, userID, "")
	// 主编排确认敏感操作后据文本标记放行
	if hasConfirmMarker(text) {
		ctx = apitools.WithConfirmed(ctx, true)
	}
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
	agent, err := moduleagents.BuildReact(ctx, e.def, e.reg, e.chatModel)
	if err != nil {
		logx.Errorf("[A2A] 构建模块 Agent 失败[%s]: %v", e.def.Key, err)
		return
	}
	e.agent = agent
}

func (e *Executor) answer(ctx context.Context, user string) string {
	prompt := e.def.Prompt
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

// hasConfirmMarker 主编排在用户明确确认敏感操作时追加的标记
func hasConfirmMarker(text string) bool {
	return strings.Contains(text, "[用户已确认该操作")
}
