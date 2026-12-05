package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// Server 一个独立 A2A Agent 的 HTTP 服务（AgentCard + JSON-RPC message/send / message/stream）
type Server struct {
	card     AgentCard
	executor *Executor
	addr     string
	httpSrv  *http.Server
}

func NewServer(card AgentCard, executor *Executor, addr string) *Server {
	return &Server{card: card, executor: executor, addr: addr}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/agent-card.json", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodOptions {
			writeRPCError(w, http.StatusMethodNotAllowed, nil, -32601, "method not allowed")
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeJSON(w, s.card)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"status": "healthy", "agent": s.card.Name})
	})
	// catch-all：只接受 POST；其它方法返回一致的 JSON-RPC 错误格式
	mux.HandleFunc("/", s.handleRPC)
	return withCORS(mux)
}

// withCORS 补全跨域头并处理 OPTIONS 预检，否则浏览器连 agent-card.json 都拉不到。
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Vary", "Origin")
		h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		h.Set("Access-Control-Expose-Headers", "Content-Type")
		h.Set("Access-Control-Max-Age", "86400")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Start 使用带超时的 http.Server 启动，并同步返回监听错误（便于优雅退出）。
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("A2A Agent [%s] 监听 %s 失败: %w", s.card.Name, s.addr, err)
	}
	s.httpSrv = &http.Server{
		Addr:              s.addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		// message/stream 是长连接 SSE，需要较长的写超时
		WriteTimeout: 10 * time.Minute,
		IdleTimeout:  120 * time.Second,
	}
	go func() {
		logx.Infof("A2A Agent [%s] 启动在 %s", s.card.Name, s.addr)
		if err := s.httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			logx.Errorf("A2A Agent [%s] 运行结束: %v", s.card.Name, err)
		}
	}()
	return nil
}

// Shutdown 优雅关闭。
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpSrv == nil {
		return nil
	}
	return s.httpSrv.Shutdown(ctx)
}

func (s *Server) handleRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeRPCError(w, http.StatusMethodNotAllowed, nil, -32600, "method not allowed: only POST is supported")
		return
	}
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPCError(w, http.StatusOK, nil, -32700, "parse error")
		return
	}

	switch req.Method {
	case "message/send":
		s.handleSend(w, r, req)
	case "message/stream":
		if !s.card.Capabilities.Streaming {
			writeRPCError(w, http.StatusOK, req.ID, -32601, "method not found: streaming disabled")
			return
		}
		s.handleStream(w, r, req)
	default:
		writeRPCError(w, http.StatusOK, req.ID, -32601, "method not found")
	}
}

// handleSend 同步执行并返回完整 Task（短任务语义，最终状态为 completed/failed）。
func (s *Server) handleSend(w http.ResponseWriter, r *http.Request, req JSONRPCRequest) {
	text := ExtractText(req.Params.Message)
	answer := s.executor.Run(r.Context(), text, metadataInt64(req.Params.Message.Metadata, "userId"))
	task := &Task{
		ID:        uuid.NewString(),
		ContextID: resolveContextID(req.Params),
		History:   []Message{req.Params.Message},
	}
	if isFailure(answer) {
		task.Status = TaskStatus{
			State:     TaskStateFailed,
			Timestamp: nowRFC3339(),
			Message:   &Message{Role: "agent", Parts: []Part{{Kind: "text", Text: answer}}},
		}
	} else {
		task.Status = TaskStatus{
			State:     TaskStateCompleted,
			Timestamp: nowRFC3339(),
			Message:   &Message{Role: "agent", Parts: []Part{{Kind: "text", Text: answer}}},
		}
		task.Artifacts = []Artifact{{Name: s.card.Name + "结果", Parts: []Part{{Kind: "text", Text: answer}}}}
	}
	writeJSON(w, JSONRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: task})
}

// streamEvent 逐条 SSE 推送的事件体。
type streamEvent struct {
	TaskID    string     `json:"taskId"`
	ContextID string     `json:"contextId,omitempty"`
	Kind      string     `json:"kind"` // status-update | artifact-update
	Status    *TaskStatus `json:"status,omitempty"`
	Artifact  *Artifact   `json:"artifact,omitempty"`
	Final     bool        `json:"final,omitempty"`
}

// handleStream 真实 SSE：submitted → working → artifact-update* → completed/failed，并带心跳。
func (s *Server) handleStream(w http.ResponseWriter, r *http.Request, req JSONRPCRequest) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeRPCError(w, http.StatusInternalServerError, req.ID, -32603, "streaming not supported by server")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	taskID := uuid.NewString()
	ctxID := resolveContextID(req.Params)
	text := ExtractText(req.Params.Message)
	userID := metadataInt64(req.Params.Message.Metadata, "userId")

	emit := func(kind string, ev streamEvent) error {
		ev.TaskID = taskID
		ev.ContextID = ctxID
		ev.Kind = kind
		raw, _ := json.Marshal(JSONRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: taskAsEvent(ev)})
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	// 1) submitted
	if err := emit("status-update", streamEvent{
		Status: &TaskStatus{State: TaskStateSubmitted, Timestamp: nowRFC3339()},
	}); err != nil {
		return
	}
	// 2) working
	if err := emit("status-update", streamEvent{
		Status: &TaskStatus{State: TaskStateWorking, Timestamp: nowRFC3339(),
			Message: &Message{Role: "agent", Parts: []Part{{Kind: "text", Text: "正在处理..."}}}},
	}); err != nil {
		return
	}

	// 执行放在 goroutine，主协程负责 SSE 心跳，避免长时间阻塞导致连接被网关掐断
	answerCh := make(chan string, 1)
	go func() {
		ans := s.executor.Run(r.Context(), text, userID)
		answerCh <- ans
	}()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	var answer string
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case answer = <-answerCh:
			goto finished
		}
	}

finished:
	if isFailure(answer) {
		_ = emit("status-update", streamEvent{
			Status: &TaskStatus{State: TaskStateFailed, Timestamp: nowRFC3339(),
				Message: &Message{Role: "agent", Parts: []Part{{Kind: "text", Text: answer}}}},
			Final: true,
		})
		return
	}

	// 3) artifact-update：逐段 flush 回答内容
	artifactID := uuid.NewString()
	runes := []rune(answer)
	const chunkSize = 64
	for i := 0; i < len(runes); i += chunkSize {
		end := i + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		art := &Artifact{
			ArtifactID: artifactID,
			Name:       s.card.Name + "结果",
			Parts:      []Part{{Kind: "text", Text: string(runes[i:end])}},
			Append:     i > 0,
			LastChunk:  end == len(runes),
		}
		if err := emit("artifact-update", streamEvent{Artifact: art}); err != nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(runes) == 0 {
		_ = emit("artifact-update", streamEvent{Artifact: &Artifact{
			ArtifactID: artifactID, Name: s.card.Name + "结果", Parts: []Part{{Kind: "text", Text: ""}}, LastChunk: true,
		}})
	}

	// 4) completed
	_ = emit("status-update", streamEvent{
		Status: &TaskStatus{State: TaskStateCompleted, Timestamp: nowRFC3339(),
			Message: &Message{Role: "agent", Parts: []Part{{Kind: "text", Text: answer}}}},
		Final: true,
	})
}

// taskAsEvent 让 SSE 的每条 result 保持 Task 形状（携带 status 或 artifact），便于 A2A 客户端解析。
func taskAsEvent(ev streamEvent) *Task {
	t := &Task{ID: ev.TaskID, ContextID: ev.ContextID}
	switch ev.Kind {
	case "artifact-update":
		if ev.Artifact != nil {
			t.Artifacts = []Artifact{*ev.Artifact}
		}
	default:
		if ev.Status != nil {
			t.Status = *ev.Status
		}
	}
	if ev.Final && t.Status.State == "" {
		t.Status.State = TaskStateCompleted
	}
	return t
}

// resolveContextID 多轮会话共享 ID：优先 params.contextId，其次 message.contextId / metadata.contextId，缺省才生成。
func resolveContextID(p JSONRPCParams) string {
	if v := strings.TrimSpace(p.ContextID); v != "" {
		return v
	}
	if v := strings.TrimSpace(p.Message.ContextID); v != "" {
		return v
	}
	if v, ok := p.Message.Metadata["contextId"].(string); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return uuid.NewString()
}

func metadataInt64(m map[string]any, key string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case float64: // JSON 反序列化到 map[string]any 时数字恒为 float64（主要分支）
		return int64(v)
	case json.Number:
		n, _ := v.Int64()
		return n
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case uint64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return n
	}
	return 0
}

func isFailure(answer string) bool {
	a := strings.TrimSpace(answer)
	return strings.HasPrefix(a, "执行失败") || strings.HasPrefix(a, "Agent 暂时不可用") || a == "Agent 大模型未配置"
}

func nowRFC3339() string { return time.Now().UTC().Format(time.RFC3339) }

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}

func writeRPCError(w http.ResponseWriter, httpStatus int, id any, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if httpStatus != http.StatusOK {
		w.WriteHeader(httpStatus)
	}
	_ = json.NewEncoder(w).Encode(JSONRPCResponse{
		JSONRPC: "2.0", ID: id, Error: &RPCError{Code: code, Message: msg},
	})
}
