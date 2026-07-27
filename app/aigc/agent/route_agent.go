package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// AgentType Agent类型（每个子Agent对应一个后端服务模块）
type AgentType string

const (
	AgentTypeChat      AgentType = "chat"      // 通用对话（无特定模块）
	AgentTypeCourse    AgentType = "course"    // 课程模块 → course服务接口
	AgentTypeTrade     AgentType = "trade"     // 交易模块 → trade服务接口
	AgentTypeUser      AgentType = "user"      // 用户模块 → user服务接口

	// 兼容旧名称
	AgentTypeRecommend = AgentTypeCourse
	AgentTypeBuy       = AgentTypeTrade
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

const routePrompt = `你是一个意图分类器。根据用户的问题，判断应该由哪个子Agent来处理。

可选的子Agent（每个负责一个后端服务模块）：
1. "course" - 课程模块(CourseAgent)：查询课程、推荐课程、课程分类、课程详情
2. "trade" - 交易模块(TradeAgent)：购买课程、下单、支付、订单查询、退款、购物车
3. "user" - 用户模块(UserAgent)：用户信息、学习进度、学习记录、个人中心
4. "chat" - 通用对话(ChatAgent)：其他一般性问题、技术问答、学习建议

请只返回一个JSON对象：
{"agent_type": "course|trade|user|chat", "confidence": 0.9, "summary": "用户意图简述"}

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
	if strings.Contains(content, "course") || strings.Contains(content, "recommend") {
		result.AgentType = AgentTypeCourse
	} else if strings.Contains(content, "trade") || strings.Contains(content, "buy") {
		result.AgentType = AgentTypeTrade
	} else if strings.Contains(content, "user") {
		result.AgentType = AgentTypeUser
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

	// 交易模块关键词 → TradeAgent
	tradeKeywords := []string{"购买", "下单", "支付", "付款", "多少钱", "价格", "便宜", "优惠", "打折", "充值", "订单", "退款", "购物车", "买单"}
	for _, kw := range tradeKeywords {
		if strings.Contains(q, kw) {
			return AgentTypeTrade
		}
	}

	// 用户模块关键词 → UserAgent
	userKeywords := []string{"我的", "学习进度", "学习记录", "个人信息", "账号", "头像", "昵称", "已购", "我的课程", "学习计划"}
	for _, kw := range userKeywords {
		if strings.Contains(q, kw) {
			return AgentTypeUser
		}
	}

	// 课程模块关键词 → CourseAgent
	courseKeywords := []string{"推荐", "有什么课", "哪些课", "学什么", "课程", "适合", "入门", "进阶", "找课", "搜课", "分类"}
	for _, kw := range courseKeywords {
		if strings.Contains(q, kw) {
			return AgentTypeCourse
		}
	}

	return AgentTypeChat
}
