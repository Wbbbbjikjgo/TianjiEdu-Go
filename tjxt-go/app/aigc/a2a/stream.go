package a2a

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"tjxt/common/core/ctxdata"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/rest/httpx"
)

const generalSystemPrompt = "你是天机学堂的AI助手“小天”，友好专业。可帮用户查询课程、订单、学习进度、考试题目、优惠券等；涉及下单/支付/短信等敏感操作需先确认。简洁中文回答。"

var planHints = []string{"并且", "然后", "同时", "顺便", "规划", "计划", "先", "再帮", "并帮我", "依次", "分别"}

func shouldPlan(question string) bool {
	for _, h := range planHints {
		if strings.Contains(question, h) {
			return true
		}
	}
	return false
}

type streamRequest struct {
	Question       string `json:"question"`
	ConversationId string `json:"conversationId,optional"`
	Confirm        bool   `json:"confirm,optional"`
	Plan           bool   `json:"plan,optional"`
}

// StreamChat POST /a2a/chat/stream —— 流式 Agent 编排
func StreamChat(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req streamRequest
		if err := httpx.Parse(r, &req); err != nil || strings.TrimSpace(req.Question) == "" {
			http.Error(w, "question required", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		convId := req.ConversationId
		if convId == "" {
			convId = uuid.New().String()
		}
		flush := func() {
			defer func() { _ = recover() }()
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		send := func(eventType string, data any) {
			payload, _ := json.Marshal(map[string]any{"type": eventType, "data": data})
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flush()
		}
		done := func() {
			fmt.Fprintf(w, "data: [DONE]\n\n")
			flush()
		}

		send("session", map[string]string{"conversationId": convId})
		ctx := r.Context()
		userID := ctxdata.GetUserId(ctx)
		rt.Context.AddMessage(convId, "user", req.Question)
		confirm := req.Confirm || IsConfirm(req.Question)
		if rt.Preferences != nil {
			rt.Preferences.Update(userID, req.Question)
		}

		if rt.Guard != nil {
			if ok, reason := CheckInput(req.Question); !ok {
				send("content", reason)
				rt.Context.AddMessage(convId, "assistant", reason)
				done()
				return
			}
		}

		if req.Plan || shouldPlan(req.Question) {
			rt.streamPlan(ctx, convId, req.Question, userID, confirm, send)
			done()
			return
		}

		send("thinking", map[string]string{"step": "route", "content": "主Agent: 正在识别意图..."})
		res := rt.Router.Route(ctx, convId, req.Question, userID, confirm)

		if res.Agent == "" || res.Agent == "general" {
			send("thinking", map[string]string{"step": "dispatch", "content": "主Agent: 意图=通用对话 → ChatAgent"})
			answer := rt.streamAnswer(ctx, convId, generalSystemPrompt, send)
			if strings.TrimSpace(answer) == "" {
				answer = generalSystemPrompt
			}
			rt.Context.AddMessage(convId, "assistant", answer)
			rt.remember(ctx, convId, req.Question, res)
			rt.persist(convId, req.Question, answer)
			done()
			return
		}

		send("thinking", map[string]string{
			"step":    "dispatch",
			"content": fmt.Sprintf("主Agent: 意图=%s → %s，调用工具 %s", res.Intent, res.Agent, res.Skill),
		})

		if res.Interrupt != nil {
			send("interrupt", res.Interrupt)
		}

		if len(res.Missing) > 0 || res.NeedConfirm {
			send("content", res.Message)
			rt.Context.AddMessage(convId, "assistant", res.Message)
			rt.persist(convId, req.Question, res.Message)
			done()
			return
		}
		if !res.Success {
			msg := "处理失败：" + firstNonEmpty(res.Message, "未知错误")
			send("content", msg)
			rt.Context.AddMessage(convId, "assistant", msg)
			rt.persist(convId, req.Question, msg)
			done()
			return
		}

		send("tool_call", map[string]any{
			"tool": res.Skill, "label": res.Agent, "params": maskParams(res.Slots),
		})
		send("tool_result", map[string]any{
			"tool": res.Skill, "label": res.Agent, "render": "json", "count": 1, "result": res.Data,
		})

		answer := rt.streamAnswer(ctx, convId, buildAgentSystem(res), send)
		if strings.TrimSpace(answer) == "" {
			answer = formatAnswer(res)
		}
		rt.Context.AddMessage(convId, "assistant", answer)
		rt.remember(ctx, convId, req.Question, res)
		rt.persist(convId, req.Question, answer)
		done()
	}
}

func (rt *Runtime) streamPlan(ctx context.Context, convId, question string, userID int64, confirm bool, send func(string, any)) {
	send("thinking", map[string]string{"step": "plan", "content": "主Agent: 正在拆解多步任务..."})
	steps, err := rt.Planner.Plan(ctx, question, userID)
	if err != nil || len(steps) == 0 {
		send("content", "抱歉，暂时无法拆解该任务。")
		return
	}
	for _, s := range steps {
		send("thinking", map[string]string{
			"step":    "plan",
			"content": fmt.Sprintf("计划%d: %s.%s（%s）", s.Step, s.Agent, s.Skill, s.Reason),
		})
	}

	collected := make([]map[string]any, 0, len(steps))
	for _, s := range steps {
		params := s.Params
		if params == nil {
			params = map[string]any{}
		}
		if userID > 0 {
			if _, ok := params["userId"]; !ok {
				params["userId"] = userID
			}
		}
		send("tool_call", map[string]any{"tool": s.Skill, "label": s.Agent, "params": maskParams(params)})

		start := nowMillis()
		res := rt.Registry.Invoke(ctx, s.Agent, Task{Skill: s.Skill, Parameters: params, Confirm: confirm})
		if rt.Audit != nil {
			rt.Audit.Record(AuditRecord{
				ConversationID: convId, UserID: userID, Agent: s.Agent, Skill: s.Skill,
				Params: params, Success: res.Success, LatencyMS: nowMillis() - start, Error: res.Error,
			})
		}
		if !res.Success {
			msg := firstNonEmpty(res.Message, res.Error)
			if msg == "" {
				msg = "执行失败"
			}
			send("tool_result", map[string]any{"tool": s.Skill, "label": s.Agent, "render": "empty", "count": 0, "result": msg})
			send("content", msg)
			rt.Context.AddMessage(convId, "assistant", msg)
			return
		}
		send("tool_result", map[string]any{"tool": s.Skill, "label": s.Agent, "render": "json", "count": 1, "result": res.Data})
		collected = append(collected, map[string]any{"step": s.Step, "agent": s.Agent, "skill": s.Skill, "data": res.Data})
	}

	dataJSON, _ := json.Marshal(collected)
	system := "你是天机学堂智能助手。以下是多步骤工具执行结果，请综合后用简洁中文回答用户，不要编造。\n" + string(dataJSON)
	answer := rt.streamAnswer(ctx, convId, system, send)
	if strings.TrimSpace(answer) == "" {
		answer = "已完成多步任务。"
	}
	rt.Context.AddMessage(convId, "assistant", answer)
	rt.persist(convId, question, answer)
	if rt.Memory != nil {
		rt.Memory.Remember(ctx, convId, "问:"+truncate(question, 60)+" => 多步任务")
	}
}

func (rt *Runtime) streamAnswer(ctx context.Context, convId, system string, send func(string, any)) string {
	if rt.ChatModel == nil {
		return ""
	}
	if rt.Memory != nil {
		if mem := rt.Memory.Recall(ctx, convId); mem != "" {
			system += "\n【长期记忆】\n" + mem
		}
	}
	if rt.Preferences != nil {
		if pref := rt.Preferences.Recall(ctxdata.GetUserId(ctx)); pref != "" {
			system += "\n【用户偏好】" + pref
		}
	}
	msgs := []*schema.Message{schema.SystemMessage(system)}
	for _, m := range rt.Context.Messages(convId, 8) {
		role, _ := m["role"].(string)
		content, _ := m["content"].(string)
		if content == "" {
			continue
		}
		if role == "assistant" {
			msgs = append(msgs, schema.AssistantMessage(content, nil))
		} else {
			msgs = append(msgs, schema.UserMessage(content))
		}
	}
	stream, err := rt.ChatModel.Stream(ctx, msgs)
	if err != nil || stream == nil {
		return ""
	}
	defer stream.Close()
	var full strings.Builder
	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		if chunk.Content != "" {
			full.WriteString(chunk.Content)
			send("content", chunk.Content)
		}
	}
	return full.String()
}

func buildAgentSystem(res RouteResult) string {
	data, _ := json.Marshal(res.Data)
	return "你是天机学堂智能助手。请基于以下工具结果用简洁中文回答用户，不要编造。\n工具: " +
		res.Skill + "\n结果: " + string(data)
}

// PlanExecute POST /a2a/plan —— 只用规划器执行多步任务（JSON）
func PlanExecute(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req streamRequest
		if err := httpx.Parse(r, &req); err != nil || strings.TrimSpace(req.Question) == "" {
			http.Error(w, "question required", http.StatusBadRequest)
			return
		}
		convId := req.ConversationId
		if convId == "" {
			convId = uuid.New().String()
		}
		userID := ctxdata.GetUserId(r.Context())
		steps, err := rt.Planner.Plan(r.Context(), req.Question, userID)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()})
			return
		}
		results := rt.Planner.Execute(r.Context(), convId, steps, userID, req.Confirm)
		writeJSON(w, map[string]any{"conversationId": convId, "steps": steps, "results": results})
	}
}

// AuditHandler GET /a2a/audit
func AuditHandler(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		writeJSON(w, map[string]any{"records": rt.Audit.List(limit)})
	}
}

// MetricsHandler GET /a2a/metrics
func MetricsHandler(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, rt.Audit.Metrics())
	}
}

func (rt *Runtime) persist(convId, question, answer string) {
	if rt.Persist != nil && answer != "" {
		rt.Persist(convId, question, answer)
	}
}

func (rt *Runtime) remember(ctx context.Context, convId, question string, res RouteResult) {
	if rt.Memory == nil {
		return
	}
	line := "问:" + truncate(question, 60)
	if res.Agent != "" {
		line += " => " + res.Agent
		if res.Skill != "" {
			line += "." + res.Skill
		}
	}
	rt.Memory.Remember(ctx, convId, line)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
