package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"tjxt/app/aigc/apitools"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// ToolIntent 一个「模块 → API 路由 → 参数」的意图。
type ToolIntent struct {
	Module  string         `json:"module"`
	Tool    string         `json:"tool"`   // 工具名（= 路由）
	Params  map[string]any `json:"params"` // 已提取/合并的参数
	Missing []string       `json:"missing"`
	Reason  string         `json:"reason,omitempty"`
}

// IntentResult 意图识别结果。Tools 支持「一次提问包含多个意图/多个工具」。
type IntentResult struct {
	Intent     string         `json:"intent"`     // 主意图（= 首个工具的模块）
	Confidence float64        `json:"confidence"` // 置信度
	Slots      map[string]any `json:"slots"`      // 聚合槽位
	Tools      []ToolIntent   `json:"tools"`      // 多工具计划
}

// IntentRecognizer 意图识别器（分层：模块→API→参数，LLM + 规则兜底）
type IntentRecognizer struct {
	chatModel model.ToolCallingChatModel
	routes    []apitools.Route
	byName    map[string]apitools.Route
}

func NewIntentRecognizer(m model.ToolCallingChatModel) *IntentRecognizer {
	return &IntentRecognizer{chatModel: m, byName: map[string]apitools.Route{}}
}

// SetTools 注入后端 API 目录，用于「先模块后接口再参数」的分层识别。
func (r *IntentRecognizer) SetTools(routes []apitools.Route) {
	r.routes = routes
	r.byName = make(map[string]apitools.Route, len(routes))
	for _, rt := range routes {
		r.byName[rt.ToolName] = rt
	}
}

// ===== 分层工具意图识别 =====

// RecognizeTools 识别「模块→API 路由→参数」的多意图计划，并检测每个工具的缺失必填参数。
// acc 为会话已累积的槽位（补槽/多轮时合并）。
func (r *IntentRecognizer) RecognizeTools(ctx context.Context, text string, acc map[string]any) IntentResult {
	res := IntentResult{Slots: map[string]any{}, Confidence: 0.6}
	if acc != nil {
		for k, v := range acc {
			res.Slots[k] = v
		}
	}

	var tools []ToolIntent
	if r.chatModel != nil && len(r.routes) > 0 {
		tools = r.recognizeToolsLLM(ctx, text)
	}
	if len(tools) == 0 {
		tools = r.recognizeToolsRule(text)
	}

	// 合并会话已累积槽位 + 计算缺失
	for i := range tools {
		if tools[i].Params == nil {
			tools[i].Params = map[string]any{}
		}
		for k, v := range res.Slots {
			if _, exists := tools[i].Params[k]; !exists && !isEmptyValue(v) {
				tools[i].Params[k] = v
			}
		}
		r.Normalize(tools[i].Tool, tools[i].Params)
		tools[i].Missing = r.missingParams(tools[i].Tool, tools[i].Params)
		for k, v := range tools[i].Params {
			res.Slots[k] = v
		}
	}
	res.Tools = tools
	if len(tools) > 0 {
		res.Intent = tools[0].Module
		res.Confidence = 0.85
	} else {
		res.Intent = "general_qa"
		res.Confidence = 0.5
	}
	return res
}

func (r *IntentRecognizer) recognizeToolsLLM(ctx context.Context, text string) []ToolIntent {
	prompt := fmt.Sprintf(`你是天机学堂的「模块→接口→参数」分层意图/工具规划器。后端按模块划分，每个模块下有多个 HTTP API（工具）。

请严格按三步判断：
① 先确定用户要哪个【模块】的功能；
② 再选该模块下的具体【API 工具】；
③ 再抽取该工具需要的【参数】。

下面是全部模块与工具。格式：工具名 | 方法 路径 | 说明 | 参数（! = 必填，? = 可选，含类型与示例）：
%s

用户输入：%s

输出要求：
1) 一个输入可能包含多个意图/多个工具，必须全部列出。例如“我买了哪些课，顺便看下订单和优惠券” → learning + trade + promotion 三个工具。
2) tool 必须是上面列出的工具名，绝不编造。
3) params 的 key 必须来自该工具的“参数”列表，不要发明新参数名；数组用 JSON 数组。
4) 路径参数（如 id / courseId / orderId）能从文本抽取就填；抽不到就不要编，留空（系统会弹窗让用户补充）。
5) 只返回 JSON，不要 markdown、不要解释。

输出格式：
{"tools":[{"module":"模块名","tool":"工具名","params":{},"reason":"原因"}]}

示例1（多意图，无参数）：
用户：我买了哪些课，顺便看下订单和优惠券
{"tools":[
{"module":"learning","tool":"learning_GET_lessons_page","params":{},"reason":"查我的课程"},
{"module":"trade","tool":"trade_GET_orders_page","params":{},"reason":"查订单"},
{"module":"promotion","tool":"promotion_GET_coupons_list","params":{},"reason":"查优惠券"}
]}

示例2（带参数）：
用户：帮我查课程1的学习进度
{"tools":[{"module":"learning","tool":"learning_GET_learning_records_course_courseId","params":{"courseId":1},"reason":"课程1学习进度"}]}

示例3（缺必填参数时 params 留空，交给系统补槽）：
用户：查一下我的学习进度
{"tools":[{"module":"learning","tool":"learning_GET_learning_records_course_courseId","params":{},"reason":"缺 courseId，待用户补充"}]}`, r.toolCatalog(), text)

	resp, err := r.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你只输出 JSON。"),
		schema.UserMessage(prompt),
	})
	if err != nil || resp == nil {
		return nil
	}
	content := stripCodeFence(resp.Content)
	start, end := strings.Index(content, "{"), strings.LastIndex(content, "}")
	if start < 0 || end <= start {
		return nil
	}
	var out struct {
		Tools []ToolIntent `json:"tools"`
	}
	if err := json.Unmarshal([]byte(content[start:end+1]), &out); err != nil {
		return nil
	}
	var valid []ToolIntent
	for _, t := range out.Tools {
		rt, ok := r.byName[t.Tool]
		if !ok {
			continue
		}
		t.Module = rt.Module
		if t.Params == nil {
			t.Params = map[string]any{}
		}
		valid = append(valid, t)
	}
	return valid
}

func (r *IntentRecognizer) recognizeToolsRule(text string) []ToolIntent {
	base := ruleRecognize(text)
	toolName := fallbackTool[base.Intent]
	if toolName == "" {
		return nil
	}
	rt, ok := r.byName[toolName]
	if !ok {
		return []ToolIntent{{Module: guessModule(base.Intent), Tool: toolName, Params: base.Slots, Reason: "规则兜底"}}
	}
	return []ToolIntent{{Module: rt.Module, Tool: rt.ToolName, Params: base.Slots, Reason: "规则兜底"}}
}

// MissingFor 返回某工具缺失的必填参数（供补槽续接时重新校验）。
func (r *IntentRecognizer) MissingFor(toolName string, params map[string]any) []string {
	return r.missingParams(toolName, params)
}

// Normalize 依据目标路由的参数定义，在单数/复数 ID 之间自动对齐
// （如工具要 courseIds，但用户只给了 courseId → 自动转成 [courseId]）。
func (r *IntentRecognizer) Normalize(toolName string, params map[string]any) {
	rt, ok := r.byName[toolName]
	if !ok || params == nil {
		return
	}
	needs := make(map[string]bool, len(rt.Params))
	for _, p := range rt.Params {
		needs[p.Name] = true
	}
	pluralToSingular := map[string]string{
		"courseIds": "courseId", "couponIds": "couponId", "questionIds": "questionId",
		"studentIds": "studentId", "teacherIds": "teacherId", "menuIds": "menuId",
		"privilegeIds": "privilegeId", "sectionIds": "sectionId", "chapterIds": "chapterId",
		"bizIds": "bizId", "mediaIds": "mediaId", "courseIdList": "courseId",
	}
	for plural, singular := range pluralToSingular {
		if needs[plural] {
			if _, exists := params[plural]; !exists {
				if v, exists := params[singular]; exists && !isEmptyValue(v) {
					params[plural] = []any{v}
				}
			}
		}
		if needs[singular] {
			if _, exists := params[singular]; !exists {
				if v, exists := params[plural]; exists {
					if first, ok := firstOf(v); ok {
						params[singular] = first
					}
				}
			}
		}
	}
}

func firstOf(v any) (any, bool) {
	switch t := v.(type) {
	case []any:
		if len(t) > 0 {
			return t[0], true
		}
	case []int64:
		if len(t) > 0 {
			return t[0], true
		}
	case []string:
		if len(t) > 0 {
			return t[0], true
		}
	}
	return nil, false
}

func (r *IntentRecognizer) missingParams(toolName string, params map[string]any) []string {
	rt, ok := r.byName[toolName]
	if !ok {
		return nil
	}
	var missing []string
	for _, p := range rt.Params {
		if !p.Required {
			continue
		}
		v, exists := params[p.Name]
		if !exists || isEmptyValue(v) {
			missing = append(missing, p.Name)
		}
	}
	return missing
}

func (r *IntentRecognizer) toolCatalog() string {
	var sb strings.Builder

	// 1) 先给全部模块清单，让模型先做“模块级”判断
	sb.WriteString("【模块清单】\n")
	seen := map[string]bool{}
	for _, rt := range r.routes {
		if seen[rt.Module] {
			continue
		}
		seen[rt.Module] = true
		sb.WriteString(fmt.Sprintf("- %s：%s\n", rt.Module, apitools.ModuleDesc[rt.Module]))
	}

	// 2) 再按模块列出全部工具，每个工具带参数（必填/可选 + 类型 + 示例）
	sb.WriteString("\n【各模块工具】\n")
	lastModule := ""
	for _, rt := range r.routes {
		if rt.Module != lastModule {
			sb.WriteString(fmt.Sprintf("\n【模块 %s】\n", rt.Module))
			lastModule = rt.Module
		}
		sb.WriteString(fmt.Sprintf("- %s | %s %s | %s | 参数: %s\n",
			rt.ToolName, rt.Method, rt.Path, rt.Summary, paramBrief(rt)))
	}
	return sb.String()
}

// paramBrief 把工具参数压成一行：name:type! 例:xxx（! 必填，? 可选）。
func paramBrief(rt apitools.Route) string {
	if len(rt.Params) == 0 {
		return "无"
	}
	parts := make([]string, 0, len(rt.Params))
	for _, p := range rt.Params {
		mark := "?"
		if p.Required {
			mark = "!"
		}
		s := p.Name + ":" + p.Type + mark
		if p.Example != "" {
			s += " 例:" + p.Example
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ", ")
}

// ===== 规则兜底 =====

var fallbackTool = map[string]string{
	"course_query":      "course_GET_courses_page",
	"search_course":     "search_GET_courses_name",
	"course_detail":     "course_GET_courses_baseInfo_id",
	"course_category":   "course_GET_categorys_getAllOfOneLevel",
	"order_query":       "trade_GET_orders_page",
	"order_create":      "trade_POST_orders_placeOrder",
	"learning_progress": "learning_GET_learning_records_course_courseId",
	"exam_query":        "exam_GET_questions_list",
	"coupon_query":      "promotion_GET_coupons_list",
	"remark_liked":      "remark_GET_likes_list",
	"user_info":         "user_GET_users_me",
	"role_query":        "auth_GET_roles_list",
	"message_send":      "message_POST_sms_message",
}

func guessModule(intent string) string {
	switch intent {
	case "course_query", "course_detail", "course_category":
		return "course"
	case "search_course":
		return "search"
	case "order_query", "order_create":
		return "trade"
	case "learning_progress":
		return "learning"
	case "exam_query":
		return "exam"
	case "coupon_query":
		return "promotion"
	case "remark_liked":
		return "remark"
	case "user_info":
		return "user"
	case "role_query":
		return "auth"
	case "message_send":
		return "message"
	}
	return ""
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

// IsConfirm 判断用户是否在明确确认敏感操作/继续任务。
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

// ===== 小工具 =====

func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		parts := strings.Split(s, "```")
		if len(parts) >= 2 {
			s = parts[1]
		}
		s = strings.TrimPrefix(s, "json")
		s = strings.TrimSpace(s)
	}
	return s
}

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == ""
	case float64:
		return t == 0
	case int:
		return t == 0
	case int64:
		return t == 0
	case []any:
		return len(t) == 0
	case []string:
		return len(t) == 0
	case []int64:
		return len(t) == 0
	}
	return false
}
