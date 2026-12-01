package core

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
- knowledge_query 平台介绍/售后/活动/规则/社区等知识库问题
- general_qa 其它

slots 可包含：courseId, orderId, couponId, roleId, userId, keyword, phone, status, courseIds, questionIds。
只返回 JSON，不要其它文字。`

func (r *IntentRecognizer) Recognize(ctx context.Context, text string) IntentResult {
	res := ruleRecognize(text)
	if r.chatModel != nil {
		if llmRes, ok := r.recognizeLLM(ctx, text); ok {
			res = llmRes
		}
	}
	if res.Intent == "general_qa" && isKnowledgeQuery(text) {
		res.Intent = "knowledge_query"
		if res.Confidence < 0.75 {
			res.Confidence = 0.75
		}
	}
	return res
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

var knowledgeKeywords = []string{
	"退款", "退课", "售后", "发票", "换课", "下架", "转让",
	"注册", "登录", "密码", "验证码", "注销", "换绑", "账号被盗",
	"支付失败", "扣款", "掉单", "支付方式", "支付宝", "微信支付",
	"天机学堂是什么", "平台介绍", "靠谱", "资质", "合作院校", "合作企业",
	"讲师", "师资", "学员规模", "课程数量", "区别", "竞品",
	"企业文化", "使命", "愿景", "价值观", "奖项", "荣誉",
	"领券", "满减", "秒杀", "拼团", "活动", "VIP", "会员", "积分", "签到", "邀请好友",
	"考试", "结业", "认证", "补考", "证书", "成绩",
	"无法播放", "卡顿", "闪退", "崩溃", "进度不同步", "网络异常",
	"联系客服", "客服", "投诉", "反馈",
	"版权", "隐私", "个人信息", "数据安全",
	"企业培训", "团购", "企业账号", "定制",
	"社区", "论坛", "问答", "讨论",
}

// IsConfirm 判断用户是否在明确确认敏感操作/继续任务（收紧，避免“好课程/可以查”之类误触发）
func IsConfirm(text string) bool {
	t := normalizeConfirm(text)
	if t == "" {
		return false
	}
	switch t {
	case "确认", "确定", "继续", "同意", "是的", "好", "好的", "好呀", "好吧", "ok", "yes", "y":
		return true
	}
	for _, p := range []string{"确认", "确定", "同意", "继续"} {
		if strings.HasPrefix(t, p) && len([]rune(t)) <= 6 {
			return true
		}
	}
	return false
}

func normalizeConfirm(text string) string {
	t := strings.ToLower(strings.TrimSpace(text))
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\n', '，', ',', '。', '.', '！', '!', '？', '?', '~', '～', '、', '：', ':':
			return -1
		}
		return r
	}, t)
}

func isKnowledgeQuery(text string) bool {
	lower := strings.ToLower(text)
	for _, kw := range knowledgeKeywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}
