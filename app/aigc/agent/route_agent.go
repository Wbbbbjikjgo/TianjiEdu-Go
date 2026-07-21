package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// AgentType Agent类型
type AgentType string

const (
	AgentTypeChat      AgentType = "chat"      // 通用对话
	AgentTypeRecommend AgentType = "recommend"  // 课程推荐
	AgentTypeBuy       AgentType = "buy"        // 购买引导
)

// RouteAgent 路由Agent - 根据用户意图分发到不同Agent
type RouteAgent struct {
	chatModel model.ChatModel
}

// RouteResult 路由结果
type RouteResult struct {
	AgentType AgentType `json:"agent_type"`
	Confidence float64  `json:"confidence"`
	Summary   string    `json:"summary"`
}

// NewRouteAgent 创建路由Agent
func NewRouteAgent(chatModel model.ChatModel) *RouteAgent {
	return &RouteAgent{chatModel: chatModel}
}

const routePrompt = `你是一个意图分类器。根据用户的问题，判断应该由哪个Agent来处理。

可选的Agent类型：
1. "recommend" - 课程推荐：用户想了解课程、找课程、求推荐课程
2. "buy" - 购买引导：用户想购买课程、了解价格、下单、支付相关
3. "chat" - 通用对话：其他一般性问题、技术问答、学习建议

请只返回一个JSON对象，格式如下：
{"agent_type": "recommend|buy|chat", "confidence": 0.9, "summary": "用户意图简述"}

注意：只返回JSON，不要有其他文字。`

// Route 分析用户意图并路由
func (a *RouteAgent) Route(ctx context.Context, question string) (*RouteResult, error) {
	messages := []*schema.Message{
		schema.SystemMessage(routePrompt),
		schema.UserMessage(question),
	}

	resp, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("路由分析失败: %w", err)
	}

	// 解析返回的JSON
	content := strings.TrimSpace(resp.Content)
	// 提取JSON部分
	if idx := strings.Index(content, "{"); idx >= 0 {
		content = content[idx:]
	}
	if idx := strings.LastIndex(content, "}"); idx >= 0 {
		content = content[:idx+1]
	}

	result := &RouteResult{}
	// 简单解析
	if strings.Contains(content, "recommend") {
		result.AgentType = AgentTypeRecommend
	} else if strings.Contains(content, "buy") {
		result.AgentType = AgentTypeBuy
	} else {
		result.AgentType = AgentTypeChat
	}
	result.Confidence = 0.85
	result.Summary = question

	return result, nil
}

// QuickRoute 快速路由（基于关键词匹配，不调用LLM）
func QuickRoute(question string) AgentType {
	q := strings.ToLower(question)

	// 购买相关关键词
	buyKeywords := []string{"购买", "下单", "支付", "付款", "多少钱", "价格", "便宜", "优惠", "打折", "充值", "订单", "退款"}
	for _, kw := range buyKeywords {
		if strings.Contains(q, kw) {
			return AgentTypeBuy
		}
	}

	// 推荐相关关键词
	recommendKeywords := []string{"推荐", "有什么课", "哪些课", "学什么", "课程", "适合", "入门", "进阶", "找课", "搜课"}
	for _, kw := range recommendKeywords {
		if strings.Contains(q, kw) {
			return AgentTypeRecommend
		}
	}

	return AgentTypeChat
}
