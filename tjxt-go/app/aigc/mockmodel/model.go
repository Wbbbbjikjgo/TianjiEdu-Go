// Package mockmodel 提供一个无需任何 API Key 的 ToolCallingChatModel。
// 它根据提示词类型（意图规划 / 模块 Agent / 主 Agent）返回确定性的工具调用或文本，
// 用于在「后端模块 API 也没配置、没有任何 key」时，也能把 Agent 全链路跑起来看效果。
package mockmodel

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Model 模拟的 ToolCallingChatModel。
type Model struct {
	tools []*schema.ToolInfo
}

func New() model.ToolCallingChatModel { return &Model{} }

func (m *Model) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return &Model{tools: tools}, nil
}

func (m *Model) Stream(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg, err := m.Generate(ctx, in, opts...)
	if err != nil {
		return nil, err
	}
	return schema.StreamReaderFromArray([]*schema.Message{msg}), nil
}

func (m *Model) Generate(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var sys, all strings.Builder
	hasToolResult := false
	for _, msg := range in {
		if msg.Role == schema.System {
			sys.WriteString(msg.Content)
		}
		if msg.Role == schema.Tool {
			hasToolResult = true
		}
		all.WriteString(msg.Content)
		all.WriteString("\n")
	}
	text := all.String()

	// 意图规划
	if strings.Contains(text, "分层的意图/工具规划器") {
		q := between(text, "用户输入：", "\n\n要求：")
		return assistant(intentPlan(q)), nil
	}
	// 技能挑选
	if strings.Contains(text, "技能选择器") {
		return assistant(`{"skills":[]}`), nil
	}
	// 模块 Agent
	if strings.Contains(sys.String(), "模块 Agent") {
		if !hasToolResult {
			if name := pickSafeTool(m.tools, ""); name != "" {
				return toolCall(name, "{}"), nil
			}
			return assistant("该模块当前没有可用接口。"), nil
		}
		return assistant("已完成查询（模拟数据）：已调用本模块接口并获取结果。"), nil
	}
	// 主 Agent
	if strings.Contains(sys.String(), "主控 AI") {
		if !hasToolResult {
			name := pickModuleTool(m.tools, text)
			if name == "" {
				return assistant("你好，我是天机学堂助手（模拟模式）。"), nil
			}
			return toolCall(name, `{"instruction":"`+escape(qFromText(text))+`"}`), nil
		}
		return assistant("已为你完成处理（模拟数据）。可继续提问课程、订单、学习进度、优惠券等。"), nil
	}
	return assistant("你好，我是小天（模拟模式）。可以帮你查课程、订单、学习进度等。"), nil
}

func assistant(text string) *schema.Message {
	return schema.AssistantMessage(text, nil)
}

func toolCall(name, args string) *schema.Message {
	return schema.AssistantMessage("", []schema.ToolCall{{
		ID: "mock_call_1", Type: "function",
		Function: schema.FunctionCall{Name: name, Arguments: args},
	}})
}

func intentPlan(q string) string {
	switch {
	case strings.Contains(q, "买") || strings.Contains(q, "下单") || strings.Contains(q, "购买"):
		return `{"tools":[{"module":"trade","tool":"trade_POST_orders_placeOrder","params":{},"reason":"购买"}]}`
	case strings.Contains(q, "学习进度") || strings.Contains(q, "学习记录"):
		return `{"tools":[{"module":"learning","tool":"learning_GET_learning_records_course_courseId","params":{},"reason":"学习进度"}]}`
	case strings.Contains(q, "订单"):
		return `{"tools":[{"module":"trade","tool":"trade_GET_orders_page","params":{},"reason":"订单"}]}`
	case strings.Contains(q, "优惠券"):
		return `{"tools":[{"module":"promotion","tool":"promotion_GET_coupons_list","params":{},"reason":"优惠券"}]}`
	case strings.Contains(q, "用户") || strings.Contains(q, "我是谁") || strings.Contains(q, "个人信息"):
		return `{"tools":[{"module":"user","tool":"user_GET_users_me","params":{},"reason":"用户信息"}]}`
	case strings.Contains(q, "课程"):
		return `{"tools":[{"module":"course","tool":"course_GET_courses_page","params":{},"reason":"课程"}]}`
	default:
		return `{"tools":[]}`
	}
}

func pickModuleTool(tools []*schema.ToolInfo, text string) string {
	var fallback string
	for _, t := range tools {
		if !strings.HasPrefix(t.Name, "module_") {
			continue
		}
		if fallback == "" {
			fallback = t.Name
		}
		module := strings.TrimPrefix(t.Name, "module_")
		if strings.Contains(text, module) {
			return t.Name
		}
	}
	// 根据关键词猜模块
	guess := ""
	switch {
	case strings.Contains(text, "学习") || strings.Contains(text, "进度"):
		guess = "learning"
	case strings.Contains(text, "订单") || strings.Contains(text, "买") || strings.Contains(text, "支付"):
		guess = "trade"
	case strings.Contains(text, "优惠") || strings.Contains(text, "券"):
		guess = "promotion"
	case strings.Contains(text, "课程"):
		guess = "course"
	case strings.Contains(text, "用户") || strings.Contains(text, "个人信息"):
		guess = "user"
	}
	if guess != "" {
		for _, t := range tools {
			if t.Name == "module_"+guess {
				return t.Name
			}
		}
	}
	return fallback
}

func pickSafeTool(tools []*schema.ToolInfo, module string) string {
	for _, t := range tools {
		if !strings.Contains(t.Name, "_GET_") {
			continue
		}
		if strings.Contains(t.Name, "_id") || strings.Contains(t.Name, "Id") {
			continue
		}
		if module == "" || strings.Contains(t.Name, module) {
			return t.Name
		}
	}
	return ""
}

func qFromText(text string) string {
	if q := between(text, "用户请求：", "\n"); q != "" {
		return q
	}
	return "处理用户请求"
}

func between(s, start, end string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	s = s[i+len(start):]
	if j := strings.Index(s, end); j >= 0 {
		s = s[:j]
	}
	return strings.TrimSpace(s)
}

func escape(s string) string {
	b, _ := json.Marshal(s)
	// 去掉首尾引号，作为 JSON 字符串内容
	out := string(b)
	out = strings.TrimPrefix(out, `"`)
	out = strings.TrimSuffix(out, `"`)
	return out
}
