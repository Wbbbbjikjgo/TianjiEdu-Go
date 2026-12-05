package orchestrator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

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
	Question       string         `json:"question"`
	ConversationId string         `json:"conversationId,optional"`
	Slots          map[string]any `json:"slots,optional"`
	Confirm        bool           `json:"confirm,optional"`
}

// Chat POST /aigc/a2a/chat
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
		uid := ctxdata.GetUserId(r.Context())
		// 会话归属校验：防止拿别人的 convId 读取/写入会话（IDOR）
		if !main.CheckOwner(convId, uid) {
			http.Error(w, "forbidden: conversation does not belong to current user", http.StatusForbidden)
			return
		}
		res := main.HandleInput(r.Context(), convId, uid, Input{
			Question: req.Question, Slots: req.Slots, Confirm: req.Confirm,
		})
		out := map[string]any{
			"answer":         res.Answer,
			"conversationId": convId,
			"agent":          res.Agent,
			"intent":         res.Intent,
		}
		if res.SlotFill != nil {
			out["slotFill"] = res.SlotFill
		}
		if res.NeedConfirm {
			out["needConfirm"] = true
			out["confirm"] = res.Confirm
		}
		writeJSON(w, out)
	}
}

// Stream POST /aigc/a2a/chat/stream
//
// 真实 SSE：会话建立后立即回包；长耗时的意图识别/工具执行放在后台 goroutine，
// 期间持续发送心跳（避免 Nginx/SLB 60s 空闲超时切断），拿到结果后再推送
// slot_fill/confirm 或逐段 content。dispatch 等“执行结果”只在真正算完后发送，
// 不再提前伪造时间线。
func Stream(main *MainAgent) http.HandlerFunc {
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
		uid := ctxdata.GetUserId(r.Context())
		if !main.CheckOwner(convId, uid) {
			http.Error(w, "forbidden: conversation does not belong to current user", http.StatusForbidden)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		flusher, _ := w.(http.Flusher)
		flush := func() {
			defer func() { _ = recover() }()
			if flusher != nil {
				flusher.Flush()
			}
		}
		send := func(eventType string, data any) {
			payload, _ := json.Marshal(map[string]any{"type": eventType, "data": data})
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flush()
		}
		heartbeat := func() {
			fmt.Fprint(w, ": ping\n\n")
			flush()
		}

		send("session", map[string]string{"conversationId": convId})
		send("thinking", map[string]string{"step": "intent", "content": "主Agent: 正在识别模块/接口/参数并检查缺失..."})

		// 长任务丢到后台执行，主协程负责心跳
		done := make(chan Result, 1)
		go func() {
			done <- main.HandleInput(r.Context(), convId, uid, Input{
				Question: req.Question, Slots: req.Slots, Confirm: req.Confirm,
			})
		}()

		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		var res Result
	wait:
		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				heartbeat()
			case res = <-done:
				break wait
			}
		}

		if res.Agent == "forbidden" {
			send("error", map[string]string{"message": res.Answer})
			fmt.Fprintf(w, "data: [DONE]\n\n")
			flush()
			return
		}
		// 补槽：直接推送结构化表单，前端弹窗（不是文字提示）
		if res.SlotFill != nil {
			send("slot_fill", res.SlotFill)
			fmt.Fprintf(w, "data: [DONE]\n\n")
			flush()
			return
		}
		if res.NeedConfirm {
			send("confirm", res.Confirm)
			fmt.Fprintf(w, "data: [DONE]\n\n")
			flush()
			return
		}

		// 到这里意图/执行已经结束，再发送真实的分派信息（不再是“假进度”）
		dispatch := "主Agent: 通用对话"
		if res.Agent != "general" && res.Agent != "duplicate" {
			dispatch = fmt.Sprintf("主Agent: 意图=%s → %s", res.Intent, res.Agent)
		}
		send("thinking", map[string]string{"step": "dispatch", "content": dispatch})
		send("thinking", map[string]string{"step": "generate", "content": "正在输出回答..."})

		runes := []rune(res.Answer)
		const chunkSize = 32
		for i := 0; i < len(runes); i += chunkSize {
			end := i + chunkSize
			if end > len(runes) {
				end = len(runes)
			}
			send("content", string(runes[i:end]))
			time.Sleep(2 * time.Millisecond)
		}
		fmt.Fprintf(w, "data: [DONE]\n\n")
		flush()
	}
}

// ModuleAgents GET /aigc/agents （展示「每个模块 = 一个 Agent」的定义、提示词与工具）
func ModuleAgents(main *MainAgent) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		agents := main.ModuleAgents()
		writeJSON(w, map[string]any{
			"total":         len(agents),
			"agents":        agents,
			"specialAgents": main.SpecialAgents(),
		})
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
