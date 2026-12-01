package orchestrator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"tjxt/common/core/ctxdata"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}

type chatReq struct {
	Question       string `json:"question"`
	ConversationId string `json:"conversationId,optional"`
}

// Chat POST /aigc/a2a/chat  （主 Agent：发现并调用远程 A2A Agent）
func Chat(main *MainAgent) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req chatReq
		if err := httpx.Parse(r, &req); err != nil || strings.TrimSpace(req.Question) == "" {
			http.Error(w, "question required", http.StatusBadRequest)
			return
		}
		convId := req.ConversationId
		if convId == "" {
			convId = uuid.NewString()
		}
		res := main.Handle(r.Context(), convId, ctxdata.GetUserId(r.Context()), req.Question)
		writeJSON(w, map[string]any{
			"answer":         res.Answer,
			"conversationId": convId,
			"agent":          res.Agent,
			"intent":         res.Intent,
		})
	}
}

// Stream POST /aigc/a2a/chat/stream （SSE：主 Agent 发现远程 Agent 后流式返回）
func Stream(main *MainAgent) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req chatReq
		if err := httpx.Parse(r, &req); err != nil || strings.TrimSpace(req.Question) == "" {
			http.Error(w, "question required", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		convId := req.ConversationId
		if convId == "" {
			convId = uuid.NewString()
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

		send("session", map[string]string{"conversationId": convId})
		send("thinking", map[string]string{"step": "route", "content": "主Agent: 正在识别意图..."})

		res := main.Handle(r.Context(), convId, ctxdata.GetUserId(r.Context()), req.Question)

		dispatch := "主Agent: 通用对话 → 由主 Agent 大模型回答"
		if res.Agent != "general" {
			dispatch = fmt.Sprintf("主Agent: 意图=%s → 调用远程 A2A Agent「%s」", res.Intent, res.Agent)
		}
		send("thinking", map[string]string{"step": "dispatch", "content": dispatch})
		send("thinking", map[string]string{"step": "generate", "content": "正在生成回答..."})

		runes := []rune(res.Answer)
		for i := 0; i < len(runes); i += 8 {
			end := i + 8
			if end > len(runes) {
				end = len(runes)
			}
			send("content", string(runes[i:end]))
		}
		fmt.Fprintf(w, "data: [DONE]\n\n")
		flush()
	}
}

// Agents GET /aigc/a2a/registry/agents （注册中心发现）
func Agents(dir *Directory) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"agents": dir.List(r.Context())})
	}
}

// Card GET /aigc/a2a/registry/agents/:name/card （代理远程 AgentCard）
func Card(dir *Directory) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := pathvar.Vars(r)["name"]
		url, ok := dir.Resolve(r.Context(), name)
		if !ok {
			http.Error(w, "agent not found", http.StatusNotFound)
			return
		}
		card, err := FetchCard(r.Context(), url)
		if err != nil {
			http.Error(w, "agent card unavailable: "+err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, card)
	}
}
