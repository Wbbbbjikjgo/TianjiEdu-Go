package agents

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

// Server 一个独立 A2A Agent 的 HTTP 服务（AgentCard + JSON-RPC message/send）
type Server struct {
	card     AgentCard
	executor *Executor
	addr     string
}

func NewServer(card AgentCard, executor *Executor, addr string) *Server {
	return &Server{card: card, executor: executor, addr: addr}
}

func (s *Server) Card() AgentCard { return s.card }
func (s *Server) Addr() string    { return s.addr }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/agent-card.json", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.card)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"status": "healthy", "agent": s.card.Name})
	})
	mux.HandleFunc("/", s.handleRPC)
	return mux
}

func (s *Server) Start() {
	go func() {
		logx.Infof("A2A Agent [%s] 启动在 %s", s.card.Name, s.addr)
		if err := http.ListenAndServe(s.addr, s.Handler()); err != nil {
			logx.Errorf("A2A Agent [%s] 启动失败: %v", s.card.Name, err)
		}
	}()
}

func (s *Server) handleRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, JSONRPCResponse{JSONRPC: "2.0", ID: nil, Error: &RPCError{Code: -32700, Message: "parse error"}})
		return
	}
	if req.Method != "message/send" && req.Method != "message/stream" {
		writeJSON(w, JSONRPCResponse{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: -32601, Message: "method not found"}})
		return
	}

	text := ExtractText(req.Params.Message)
	answer := s.executor.Run(r.Context(), text, metadataInt64(req.Params.Message.Metadata, "userId"))

	task := &Task{
		ID:        uuid.NewString(),
		ContextID: req.Params.Message.MessageID,
		Status: TaskStatus{
			State:     "completed",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Message:   &Message{Role: "agent", Parts: []Part{{Kind: "text", Text: answer}}},
		},
		Artifacts: []Artifact{{Name: s.card.Name + "结果", Parts: []Part{{Kind: "text", Text: answer}}}},
		History:   []Message{req.Params.Message},
	}
	writeJSON(w, JSONRPCResponse{JSONRPC: "2.0", ID: req.ID, Result: task})
}

func metadataInt64(m map[string]any, key string) int64 {
	if m == nil {
		return 0
	}
	switch v := m[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	}
	return 0
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}
