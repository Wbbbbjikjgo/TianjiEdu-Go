package handler

import (
	"context"
	"testing"

	"github.com/cloudwego/eino-ext/components/model/qwen"
	"github.com/cloudwego/eino/schema"
)

// TestQwenChat 测试Qwen AI对话（需要API Key）
func TestQwenChat(t *testing.T) {
	apiKey := "sk-DASHSCOPE_KEY_REDACTED"

	chatModel, err := qwen.NewChatModel(context.Background(), &qwen.ChatModelConfig{
		APIKey:  apiKey,
		Model:   "qwen-max",
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
	})
	if err != nil {
		t.Fatalf("Qwen初始化失败: %v", err)
	}

	messages := []*schema.Message{
		{Role: schema.User, Content: "你好，请用一句话介绍你自己"},
	}

	resp, err := chatModel.Generate(context.Background(), messages)
	if err != nil {
		t.Fatalf("AI对话失败: %v", err)
	}

	if resp.Content == "" {
		t.Error("AI回复为空")
	}
	t.Logf("AI回复: %s", resp.Content)
}

// TestQwenStream 测试Qwen流式对话（需要API Key）
func TestQwenStream(t *testing.T) {
	apiKey := "sk-DASHSCOPE_KEY_REDACTED"

	chatModel, err := qwen.NewChatModel(context.Background(), &qwen.ChatModelConfig{
		APIKey:  apiKey,
		Model:   "qwen-max",
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
	})
	if err != nil {
		t.Fatalf("Qwen初始化失败: %v", err)
	}

	messages := []*schema.Message{
		{Role: schema.User, Content: "用三句话介绍Go语言"},
	}

	stream, err := chatModel.Stream(context.Background(), messages)
	if err != nil {
		t.Fatalf("流式对话失败: %v", err)
	}
	defer stream.Close()

	var fullAnswer string
	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		fullAnswer += chunk.Content
	}

	if fullAnswer == "" {
		t.Error("流式回复为空")
	}
	t.Logf("流式回复: %s", fullAnswer)
}
