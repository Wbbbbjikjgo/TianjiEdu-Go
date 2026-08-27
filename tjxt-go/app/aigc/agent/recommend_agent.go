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

// RecommendAgent 课程推荐Agent - 根据用户需求推荐课程
type RecommendAgent struct {
	agent     *react.Agent
	mem       *memory.RedisMemory
	chatModel model.ToolCallingChatModel
}

// RecommendAgentConfig 推荐Agent配置
type RecommendAgentConfig struct {
	ChatModel    model.ToolCallingChatModel
	RedisMem     *memory.RedisMemory
	CourseTool   tool.BaseTool
}

const recommendSystemPrompt = `你是天机学堂的课程推荐专家"小天"。

你的职责：
1. 根据用户的需求和水平，推荐最合适的课程
2. 介绍课程的特点、难度、适合人群
3. 帮助用户了解课程体系和分类

推荐规范：
- 先了解用户的学习目标和当前水平
- 推荐时说明推荐理由
- 每次推荐2-5门课程为宜
- 使用工具查询课程信息来给出准确推荐
- 如果用户描述模糊，先引导用户明确需求
- 推荐格式：课程名称 + 简要介绍 + 推荐理由`

// NewRecommendAgent 创建推荐Agent
func NewRecommendAgent(ctx context.Context, cfg *RecommendAgentConfig) (*RecommendAgent, error) {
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
			sysMsg := schema.SystemMessage(recommendSystemPrompt)
			return append([]*schema.Message{sysMsg}, msgs...)
		},
		MaxStep: 3,
	})
	if err != nil {
		return nil, fmt.Errorf("创建RecommendAgent失败: %w", err)
	}

	return &RecommendAgent{
		agent:     agent,
		mem:       cfg.RedisMem,
		chatModel: cfg.ChatModel,
	}, nil
}

// Recommend 课程推荐
func (a *RecommendAgent) Recommend(ctx context.Context, conversationID, question string) (string, error) {
	history, _ := a.mem.GetMessages(ctx, conversationID)

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(question))

	resp, err := a.agent.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("推荐失败: %w", err)
	}

	// 保存记录
	a.mem.AddMessage(ctx, conversationID, schema.UserMessage(question))
	a.mem.AddMessage(ctx, conversationID, schema.AssistantMessage(resp.Content, nil))

	return resp.Content, nil
}

// RecommendStream 流式课程推荐
func (a *RecommendAgent) RecommendStream(ctx context.Context, conversationID, question string) (<-chan string, error) {
	history, _ := a.mem.GetMessages(ctx, conversationID)

	messages := make([]*schema.Message, 0, len(history)+1)
	messages = append(messages, history...)
	messages = append(messages, schema.UserMessage(question))

	stream, err := a.agent.Stream(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("流式推荐失败: %w", err)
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
