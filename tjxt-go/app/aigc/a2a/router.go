package a2a

import (
	"context"
	"strconv"
	"strings"
	"time"

	"tjxt/pkg/observability"

	"go.opentelemetry.io/otel/attribute"
)

// RouteResult 路由结果
type RouteResult struct {
	Success     bool           `json:"success"`
	Agent       string         `json:"agent"`
	Intent      string         `json:"intent"`
	Skill       string         `json:"skill"`
	Slots       map[string]any `json:"slots"`
	Missing     []string       `json:"missingSlots,omitempty"`
	Message     string         `json:"message,omitempty"`
	NeedConfirm bool           `json:"needConfirm,omitempty"`
	Sensitive   bool           `json:"sensitive,omitempty"`
	Interrupt   *Interrupt     `json:"interrupt,omitempty"`
	Data        any            `json:"data,omitempty"`
}

var intentRoutes = map[string]struct{ Agent, Skill string }{
	"course_query":      {"course", "search_courses"},
	"course_detail":     {"course", "get_course_info"},
	"course_category":   {"course", "list_categories"},
	"order_query":       {"trade", "query_orders"},
	"order_create":      {"trade", "place_order"},
	"learning_progress": {"learning", "get_learning_record"},
	"exam_query":        {"exam", "query_questions"},
	"coupon_query":      {"promotion", "find_discount"},
	"remark_liked":      {"remark", "is_biz_liked"},
	"search_course":     {"search", "search_course_ids"},
	"user_info":         {"user", "get_user"},
	"role_query":        {"auth", "get_role"},
	"message_send":      {"message", "send_sms"},
	"knowledge_query":   {"knowledge", "search_knowledge"},
}

// Router 意图路由器（对应 A2A orchestrator/router）
type Router struct {
	registry *Registry
	intent   *IntentRecognizer
	slots    *SlotFiller
	ctxmgr   *ContextManager
	audit    *Audit
	guard    *Guard
}

func NewRouter(registry *Registry, intent *IntentRecognizer, slots *SlotFiller, ctxmgr *ContextManager, audit *Audit, guard *Guard) *Router {
	return &Router{registry: registry, intent: intent, slots: slots, ctxmgr: ctxmgr, audit: audit, guard: guard}
}

// Route 主路由：识别意图→补槽→选 Agent/Skill→校验→执行
func (r *Router) Route(ctx context.Context, convId, question string, userID int64, confirm bool) RouteResult {
	sess := r.ctxmgr.GetOrCreate(convId)
	newSlots := r.slots.Fill(question)

	if sess.Pending && sess.Agent != "" {
		if len(newSlots) == 0 && len(sess.Missing) > 0 {
			key := sess.Missing[0]
			sess.Slots[key] = parseSlotValue(key, question)
		} else {
			mergeSlots(sess.Slots, newSlots)
		}
		if sess.Skill == "search_knowledge" {
			sess.Slots["question"] = question
		}
		return r.invoke(ctx, sess, sess.Intent, sess.Agent, sess.Skill, userID, confirm)
	}

	ir := r.intent.Recognize(ctx, question)
	mergeSlots(newSlots, ir.Slots)
	sess.Intent = ir.Intent
	sess.Slots = newSlots

	route, ok := intentRoutes[ir.Intent]
	if !ok {
		sess.Agent = ""
		sess.Skill = ""
		sess.Pending = false
		r.ctxmgr.Save(sess)
		return RouteResult{Success: true, Agent: "general", Intent: ir.Intent, Slots: newSlots}
	}
	sess.Agent = route.Agent
	sess.Skill = route.Skill
	if route.Skill == "search_knowledge" {
		sess.Slots["question"] = question
	}
	return r.invoke(ctx, sess, ir.Intent, route.Agent, route.Skill, userID, confirm)
}

func (r *Router) invoke(ctx context.Context, sess *Session, intent, agentName, skill string, userID int64, confirm bool) RouteResult {
	agent, ok := r.registry.Get(agentName)
	if !ok {
		// Agent 未注册（如 RAG 未启用时的 knowledge）→ 回退到通用对话
		sess.Pending = false
		return RouteResult{Success: true, Agent: "general", Intent: intent, Skill: skill, Slots: sess.Slots}
	}
	spec, ok := agent.GetSpec(skill)
	if !ok {
		sess.Pending = false
		return RouteResult{Success: false, Agent: agentName, Intent: intent, Skill: skill, Message: "技能不存在: " + skill}
	}

	if r.guard != nil {
		if !r.guard.Rate.Allow(sess.ID) {
			sess.Pending = false
			return RouteResult{Success: false, Agent: agentName, Intent: intent, Skill: skill, Message: "操作过于频繁，请稍后再试。"}
		}
		if !r.guard.Breaker.Allow(agentName + "." + skill) {
			sess.Pending = false
			return RouteResult{Success: false, Agent: agentName, Intent: intent, Skill: skill, Message: "该服务暂时不可用，请稍后再试。"}
		}
	}

	params := prepareParams(spec, sess.Slots, userID)
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	traceCtx, span := observability.Tracer().Start(callCtx, "a2a."+agentName+"."+skill)
	defer span.End()
	span.SetAttributes(
		attribute.String("a2a.agent", agentName),
		attribute.String("a2a.skill", skill),
		attribute.Int64("a2a.userId", userID),
		attribute.String("a2a.intent", intent),
	)

	start := nowMillis()
	res := agent.HandleTask(traceCtx, Task{Skill: skill, Parameters: params, Confirm: confirm})
	if r.guard != nil {
		if res.Success || res.NeedConfirm || len(res.MissingSlots) > 0 {
			r.guard.Breaker.Success(agentName + "." + skill)
		} else {
			r.guard.Breaker.Failure(agentName + "." + skill)
		}
	}
	if r.audit != nil {
		r.audit.Record(AuditRecord{
			ConversationID: sess.ID, UserID: userID, Agent: agentName, Skill: skill,
			Sensitive: spec.Sensitive, Params: params, Success: res.Success,
			LatencyMS: nowMillis() - start, Error: res.Error,
		})
	}

	rr := RouteResult{
		Success:     res.Success,
		Agent:       agentName,
		Intent:      intent,
		Skill:       skill,
		Slots:       params,
		Missing:     res.MissingSlots,
		Message:     res.Message,
		NeedConfirm: res.NeedConfirm,
		Sensitive:   res.Sensitive,
		Data:        res.Data,
	}
	if len(res.MissingSlots) > 0 {
		rr.Interrupt = buildSupplementInterrupt(agentName, skill, spec, res.MissingSlots)
	} else if res.NeedConfirm {
		rr.Interrupt = buildApprovalInterrupt(agentName, skill, spec)
	}

	if len(res.MissingSlots) > 0 || res.NeedConfirm {
		sess.Pending = true
		sess.Missing = res.MissingSlots
	} else {
		sess.Pending = false
		sess.Missing = nil
	}
	r.ctxmgr.Save(sess)
	return rr
}

func prepareParams(spec *ToolSpec, slots map[string]any, userID int64) map[string]any {
	params := make(map[string]any, len(slots)+1)
	for k, v := range slots {
		params[k] = v
	}
	if _, ok := params["userId"]; !ok && userID > 0 {
		params["userId"] = userID
	}
	return params
}

func mergeSlots(dst, src map[string]any) {
	for k, v := range src {
		if v == nil {
			continue
		}
		if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
			continue
		}
		dst[k] = v
	}
}

func parseSlotValue(key, text string) any {
	text = strings.TrimSpace(text)
	switch key {
	case "courseId", "orderId", "couponId", "roleId", "userId":
		if n, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64); err == nil {
			return n
		}
		return text
	case "courseIds", "questionIds", "studentIds", "bizIds", "couponIds":
		return allNums(text)
	}
	return text
}

// IsConfirm 判断用户是否在确认敏感操作
func IsConfirm(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" {
		return false
	}
	for _, w := range []string{"确认", "确定", "继续", "同意", "是的", "可以", "yes", "ok", "好"} {
		if strings.EqualFold(t, w) || strings.Contains(strings.ToLower(t), strings.ToLower(w)) {
			return true
		}
	}
	return false
}
