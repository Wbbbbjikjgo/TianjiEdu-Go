package a2a

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// IntentResult 意图识别结果
type IntentResult struct {
	Intent     string         `json:"intent"`
	Confidence float64        `json:"confidence"`
	Slots      map[string]any `json:"slots"`
}

// IntentRecognizer 意图识别器（LLM + 规则兜底）
type IntentRecognizer struct {
	chatModel model.ToolCallingChatModel
}

func NewIntentRecognizer(m model.ToolCallingChatModel) *IntentRecognizer {
	return &IntentRecognizer{chatModel: m}
}

const intentPrompt = `你是天机学堂智能助手的意图识别模块。请分析用户输入，返回 JSON：
{"intent":"意图","confidence":0.9,"slots":{}}

可选意图：
- course_query 查询/推荐课程
- course_detail 课程详情
- course_category 课程分类
- order_query 查询订单
- order_create 下单/购买课程（敏感）
- learning_progress 学习进度
- exam_query 题目/试题
- coupon_query 优惠券
- remark_liked 点赞查询
- search_course 按名称搜索课程
- user_info 用户信息
- role_query 角色/权限
- message_send 发送短信（敏感）
- general_qa 其它

slots 可包含：courseId, orderId, couponId, roleId, userId, keyword, phone, status, courseIds, questionIds。
只返回 JSON，不要其它文字。`

func (r *IntentRecognizer) Recognize(ctx context.Context, text string) IntentResult {
	if r.chatModel != nil {
		if res, ok := r.recognizeLLM(ctx, text); ok {
			return res
		}
	}
	return ruleRecognize(text)
}

func (r *IntentRecognizer) recognizeLLM(ctx context.Context, text string) (IntentResult, bool) {
	msgs := []*schema.Message{
		schema.SystemMessage(intentPrompt),
		schema.UserMessage(text),
	}
	resp, err := r.chatModel.Generate(ctx, msgs)
	if err != nil || resp == nil {
		return IntentResult{}, false
	}
	content := strings.TrimSpace(resp.Content)
	if strings.HasPrefix(content, "```") {
		parts := strings.Split(content, "```")
		if len(parts) >= 2 {
			content = parts[1]
		}
		content = strings.TrimPrefix(content, "json")
		content = strings.TrimSpace(content)
	}
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start < 0 || end <= start {
		return IntentResult{}, false
	}
	var res IntentResult
	if err := json.Unmarshal([]byte(content[start:end+1]), &res); err != nil {
		return IntentResult{}, false
	}
	if res.Intent == "" {
		return IntentResult{}, false
	}
	if res.Slots == nil {
		res.Slots = map[string]any{}
	}
	if res.Confidence <= 0 {
		res.Confidence = 0.6
	}
	return res, true
}

func ruleRecognize(text string) IntentResult {
	lower := strings.ToLower(text)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(lower, strings.ToLower(w)) {
				return true
			}
		}
		return false
	}

	res := IntentResult{Confidence: 0.7, Slots: map[string]any{}}
	switch {
	case has("下单", "购买", "买课", "买课程", "支付", "报名"):
		res.Intent = "order_create"
	case has("订单"):
		res.Intent = "order_query"
	case has("学习进度", "学习记录", "学了", "进度"):
		res.Intent = "learning_progress"
	case has("题目", "试题", "考试", "做题"):
		res.Intent = "exam_query"
	case has("优惠券", "优惠", "领券", "折扣"):
		res.Intent = "coupon_query"
	case has("点赞", "赞过"):
		res.Intent = "remark_liked"
	case has("短信", "发短信", "通知"):
		res.Intent = "message_send"
	case has("角色", "权限", "role"):
		res.Intent = "role_query"
	case has("我的信息", "个人信息", "我是谁", "用户信息", "账号"):
		res.Intent = "user_info"
	case has("搜索", "找课", "搜课", "按名"):
		res.Intent = "search_course"
	case has("课程详情", "详情"):
		res.Intent = "course_detail"
	case has("分类", "类别", "一级分类"):
		res.Intent = "course_category"
	case has("课程", "推荐", "有什么课", "入门", "进阶"):
		res.Intent = "course_query"
	default:
		res.Intent = "general_qa"
		res.Confidence = 0.5
	}
	return res
}
