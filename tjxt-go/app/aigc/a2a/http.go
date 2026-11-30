package a2a

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"tjxt/common/core/ctxdata"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}

// ListAgents GET /a2a/agents
func ListAgents(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"agents": rt.Registry.List()})
	}
}

// AgentCard GET /a2a/agents/:name/card
func AgentCardHandler(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := pathvar.Vars(r)["name"]
		card, ok := rt.Registry.Card(name)
		if !ok {
			http.Error(w, "agent not found: "+name, http.StatusNotFound)
			return
		}
		writeJSON(w, card)
	}
}

// ToolsHandler GET /a2a/agents/:name/tools  返回该 Agent 的工具 schema（MCP 风格）
func ToolsHandler(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := pathvar.Vars(r)["name"]
		specs, ok := rt.Registry.Tools(name)
		if !ok {
			http.Error(w, "agent not found: "+name, http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"agent": name, "tools": specs})
	}
}

// InvokeAgent POST /a2a/agents/:name/invoke
func InvokeAgent(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := pathvar.Vars(r)["name"]
		var task Task
		if err := httpx.Parse(r, &task); err != nil {
			http.Error(w, "invalid task: "+err.Error(), http.StatusBadRequest)
			return
		}
		res := rt.Registry.Invoke(r.Context(), name, task)
		writeJSON(w, res)
	}
}

// WellKnown GET /a2a/.well-known/agent-card.json 网关名片
func WellKnown(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		skills := make([]Skill, 0)
		for _, item := range rt.Registry.List() {
			skills = append(skills, Skill{Name: item["name"].(string), Description: item["description"].(string)})
		}
		writeJSON(w, map[string]any{
			"name":         "TianjiEdu Gateway",
			"description":  "天机学堂智能助手网关，编排课程/交易/学习/考试/营销等模块 Agent",
			"version":      "1.0.0",
			"url":          strings.TrimRight(rt.BaseURL, "/"),
			"skills":       skills,
			"capabilities": map[string]any{"streaming": false, "pushNotifications": false},
			"agents":       rt.Registry.List(),
		})
	}
}

// Session GET /a2a/session/:id
func SessionHandler(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := pathvar.Vars(r)["id"]
		summary := rt.Context.Summary(id)
		if summary == nil {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		writeJSON(w, summary)
	}
}

type chatReq struct {
	Question       string `json:"question"`
	ConversationId string `json:"conversationId,optional"`
	Confirm        bool   `json:"confirm,optional"`
}

// Chat POST /a2a/chat 多智能体对话入口
func Chat(rt *Runtime) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req chatReq
		if err := httpx.Parse(r, &req); err != nil || strings.TrimSpace(req.Question) == "" {
			http.Error(w, "question required", http.StatusBadRequest)
			return
		}
		convId := req.ConversationId
		if convId == "" {
			convId = uuid.New().String()
		}
		if rt.Guard != nil {
			if ok, reason := CheckInput(req.Question); !ok {
				writeJSON(w, map[string]any{"answer": reason, "conversationId": convId})
				return
			}
		}
		userID := ctxdata.GetUserId(r.Context())
		if rt.Preferences != nil {
			rt.Preferences.Update(userID, req.Question)
		}

		rt.Context.AddMessage(convId, "user", req.Question)

		confirm := req.Confirm || IsConfirm(req.Question)
		res := rt.Router.Route(r.Context(), convId, req.Question, userID, confirm)

		var answer string
		switch {
		case res.Agent == "general" || res.Agent == "":
			answer = rt.generalAnswer(r.Context(), convId, req.Question)
		case len(res.Missing) > 0 || res.NeedConfirm:
			answer = res.Message
		case res.Success:
			answer = formatAnswer(res)
		default:
			answer = "处理失败：" + firstNonEmpty(res.Message, "未知错误")
		}

		rt.Context.AddMessage(convId, "assistant", answer)
		rt.remember(r.Context(), convId, req.Question, res)
		rt.persist(convId, req.Question, answer)
		writeJSON(w, map[string]any{
			"answer":         answer,
			"conversationId": convId,
			"intent":         res.Intent,
			"agent":          res.Agent,
			"skill":          res.Skill,
			"data":           res.Data,
			"missingSlots":   res.Missing,
			"needConfirm":    res.NeedConfirm,
			"interrupt":      res.Interrupt,
		})
	}
}

func (rt *Runtime) generalAnswer(ctx context.Context, convId, question string) string {
	if rt.ChatModel == nil {
		return "我是天机学堂智能助手，可以帮你查课程、订单、学习进度、优惠券等。"
	}
	system := "你是天机学堂的AI助手“小天”，友好专业。可帮用户查询课程、订单、学习进度、考试题目、优惠券等；涉及下单/支付/短信等敏感操作需先确认。简洁中文回答。"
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
	for _, m := range rt.Context.Messages(convId, 6) {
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
	resp, err := rt.ChatModel.Generate(ctx, msgs)
	if err != nil || resp == nil || strings.TrimSpace(resp.Content) == "" {
		return "我是天机学堂智能助手，可以帮你查课程、订单、学习进度、优惠券等。"
	}
	return resp.Content
}

func formatAnswer(res RouteResult) string {
	head := "已通过「" + res.Skill + "」处理完成"
	data, err := json.MarshalIndent(res.Data, "", "  ")
	if err != nil {
		return head
	}
	return head + "：\n" + string(data)
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
