package registry

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Server A2A 注册与发现中心（对齐 SmartVoyage registry/server.py）
type Server struct {
	mu      sync.Mutex
	entries map[string]*AgentEntry
	ttl     time.Duration
}

func NewServer(ttl time.Duration) *Server {
	if ttl <= 0 {
		ttl = 90 * time.Second
	}
	return &Server{entries: make(map[string]*AgentEntry), ttl: ttl}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/register", s.handleRegister)
	mux.HandleFunc("/unregister/", s.handleUnregister)
	mux.HandleFunc("/.well-known/agents", s.handleList)
	mux.HandleFunc("/agents/", s.handleGet)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		n := len(s.entries)
		s.mu.Unlock()
		writeJSON(w, map[string]any{"status": "healthy", "agents": n})
	})
	return mux
}

// Start 在后台启动注册中心 HTTP 服务
func (s *Server) Start(addr string) {
	go func() {
		logx.Infof("A2A Registry 启动在 %s", addr)
		if err := http.ListenAndServe(addr, s.Handler()); err != nil {
			logx.Errorf("A2A Registry 启动失败: %v", err)
		}
	}()
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var reg Registration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil || reg.Name == "" || reg.URL == "" {
		http.Error(w, "invalid registration", http.StatusBadRequest)
		return
	}

	url := strings.TrimRight(reg.URL, "/")
	desc := reg.Description
	skills := reg.Skills
	// 直接拉取 AgentCard，用卡里的 skills 注册（README/市场客户端也按这个标准）
	if card, ok := fetchAgentCard(r.Context(), url); ok {
		if card.Description != "" {
			desc = card.Description
		}
		if len(card.Skills) > 0 {
			skills = card.Skills
		}
	}

	s.mu.Lock()
	s.entries[reg.Name] = &AgentEntry{
		Name: reg.Name, URL: url,
		Description: desc, Skills: skills, LastSeen: time.Now().Unix(),
	}
	s.mu.Unlock()
	writeJSON(w, map[string]any{"ok": true, "name": reg.Name})
}

// agentCardLite 只取注册需要的字段（与 agents.AgentCard 的 JSON 结构一致）。
type agentCardLite struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	URL         string       `json:"url"`
	Skills      []AgentSkill `json:"skills"`
}

func fetchAgentCard(ctx context.Context, baseURL string) (*agentCardLite, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		strings.TrimRight(baseURL, "/")+"/.well-known/agent-card.json", nil)
	if err != nil {
		return nil, false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	var card agentCardLite
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, false
	}
	return &card, true
}

func (s *Server) handleUnregister(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/unregister/")
	s.mu.Lock()
	delete(s.entries, name)
	s.mu.Unlock()
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Unix()
	ttl := int64(s.ttl / time.Second)
	s.mu.Lock()
	list := make([]AgentEntry, 0, len(s.entries))
	for name, e := range s.entries {
		if now-e.LastSeen > ttl {
			delete(s.entries, name)
			continue
		}
		list = append(list, *e)
	}
	s.mu.Unlock()
	writeJSON(w, list)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/agents/")
	s.mu.Lock()
	e, ok := s.entries[name]
	s.mu.Unlock()
	if !ok {
		http.Error(w, "agent not found", http.StatusNotFound)
		return
	}
	writeJSON(w, e)
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}
