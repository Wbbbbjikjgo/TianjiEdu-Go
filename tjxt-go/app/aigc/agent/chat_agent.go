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

// ChatAgent 通用对话Agent - 处理一般性问答，可调用工具
type ChatAgent struct {
	agent  *react.Agent
	mem    *memory.RedisMemory
	chatModel model.ToolCallingChatModel
}

// ChatAgentConfig 对话Agent配置
type ChatAgentConfig struct {
	ChatModel model.ToolCallingChatModel
	RedisMem  *memory.RedisMemory
	Tools     []tool.BaseTool
}

const chatSystemPrompt = `你是天机学堂的AI助手"小天"，一个友好、专业的智能助教。

你的职责：
1. 帮助学员解答课程相关问题
2. 推荐合适的课程
3. 解答技术疑问
4. 提供学习建议

回答规范：
- 使用简洁清晰的中文回答
- 对于课程相关问题，可以调用工具查询课程信息
- 如果不确定答案，诚实告知用户
- 保持友好、耐心的态度
- 回答要有条理，必要时使用列表或分点说明`

// NewChatAgent 创建通用对话Agent
func NewChatAgent(ctx context.Context, cfg *ChatAgentConfig) (*ChatAgent, error) {
	tools := cfg.Tools
	if len(tools) == 0 {
		// 默认工具
		tools = []tool.BaseTool{}
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: cfg.ChatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: tools,
		},
		MessageModifier: func(ctx context.Context, msgs []*schema.Message) []*schema.Message {
			// 插入系统提示
			sysMsg := schema.SystemMessage(chatSystemPrompt)
			return append([]*schema.Message{sysMsg}, msgs...)
		},
		MaxStep: 5, // 最多5步工具调用
	})
	if err != nil {
		return nil, fmt.Errorf("创建ChatAgent失败: %w", err)
	}

	return &ChatAgent{
		agent:     agent,
		mem:       cfg.RedisMem,
		chatModel: cfg.ChatModel,
	}, nil
}

// Chat 普通对话（非流式）
func (a *ChatAgent) Chat(ctx context.Context, conversationID, question string) (string, error) {
	// 加载历史
	history, _ := a.mem.GetMessages(ctx, conversationID)

	// 构建消息
	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(question))

	// 调用Agent
	resp, err := a.agent.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("Agent对话失败: %w", err)
	}

	// 保存对话记录
	a.mem.AddMessage(ctx, conversationID, schema.UserMessage(question))
	a.mem.AddMessage(ctx, conversationID, schema.AssistantMessage(resp.Content, nil))

	return resp.Content, nil
}

// ChatStream 流式对话
func (a *ChatAgent) ChatStream(ctx context.Context, conversationID, question string) (<-chan string, error) {
	// 加载历史
	history, _ := a.mem.GetMessages(ctx, conversationID)

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(question))

	// 流式调用
	stream, err := a.agent.Stream(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("Agent流式对话失败: %w", err)
	}

	// 创建输出channel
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
		// 保存完整对话
		if fullAnswer != "" {
			a.mem.AddMessage(ctx, conversationID, schema.UserMessage(question))
			a.mem.AddMessage(ctx, conversationID, schema.AssistantMessage(fullAnswer, nil))
		}
	}()

	return ch, nil
}
