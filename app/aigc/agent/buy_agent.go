package agent

import (
	"context"
	"fmt"

	"tjxt/app/aigc/memory"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// BuyAgent 购买引导Agent - 协助用户完成课程购买
type BuyAgent struct {
	agent     *react.Agent
	mem       *memory.RedisMemory
	chatModel model.ToolCallingChatModel
}

// BuyAgentConfig 购买Agent配置
type BuyAgentConfig struct {
	ChatModel  model.ToolCallingChatModel
	RedisMem   *memory.RedisMemory
	CourseTool tool.BaseTool
}

const buySystemPrompt = `你是天机学堂的购买顾问"小天"。

你的职责：
1. 帮助用户了解课程价格和优惠信息
2. 引导用户完成购买流程
3. 解答支付、退款等相关问题

服务规范：
- 耐心解答价格和支付相关问题
- 主动告知当前优惠活动
- 引导用户加入购物车或直接下单
- 对于退款问题，说明退款政策和流程
- 使用工具查询课程价格信息
- 语气友好，不要给用户购买压力`

// NewBuyAgent 创建购买引导Agent
func NewBuyAgent(ctx context.Context, cfg *BuyAgentConfig) (*BuyAgent, error) {
	tools := []tool.BaseTool{}
	if cfg.CourseTool != nil {
		tools = append(tools, cfg.CourseTool)
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: cfg.ChatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: tools,
		},
		MessageModifier: func(ctx context.Context, msgs []*schema.Message) []*schema.Message {
			sysMsg := schema.SystemMessage(buySystemPrompt)
			return append([]*schema.Message{sysMsg}, msgs...)
		},
		MaxStep: 3,
	})
	if err != nil {
		return nil, fmt.Errorf("创建BuyAgent失败: %w", err)
	}

	return &BuyAgent{
		agent:     agent,
		mem:       cfg.RedisMem,
		chatModel: cfg.ChatModel,
	}, nil
}

// BuyChat 购买相关对话
func (a *BuyAgent) BuyChat(ctx context.Context, conversationID, question string) (string, error) {
	history, _ := a.mem.GetMessages(ctx, conversationID)

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(question))

	resp, err := a.agent.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("购买对话失败: %w", err)
	}

	a.mem.AddMessage(ctx, conversationID, schema.UserMessage(question))
	a.mem.AddMessage(ctx, conversationID, schema.AssistantMessage(resp.Content, nil))

	return resp.Content, nil
}

// BuyChatStream 流式购买对话
func (a *BuyAgent) BuyChatStream(ctx context.Context, conversationID, question string) (<-chan string, error) {
	history, _ := a.mem.GetMessages(ctx, conversationID)

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(question))

	stream, err := a.agent.Stream(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("流式购买对话失败: %w", err)
	}

	ch := make(chan string, 32)
	go func() {
		defer close(ch)
		var fullAnswer string
		for {
			chunk, err := stream.Recv()
			if err != nil {
				break
			}
			if chunk.Content != "" {
				fullAnswer += chunk.Content
				ch <- chunk.Content
			}
		}
		if fullAnswer != "" {
			a.mem.AddMessage(ctx, conversationID, schema.UserMessage(question))
			a.mem.AddMessage(ctx, conversationID, schema.AssistantMessage(fullAnswer, nil))
		}
	}()

	return ch, nil
}
