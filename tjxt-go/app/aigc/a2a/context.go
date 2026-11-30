package a2a

import (
	"sync"
	"time"
)

// ContextManager 会话上下文管理（多轮补槽）
type ContextManager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	updated  map[string]time.Time
}

func NewContextManager() *ContextManager {
	return &ContextManager{sessions: make(map[string]*Session), updated: make(map[string]time.Time)}
}

func (c *ContextManager) GetOrCreate(id string) *Session {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.sessions[id]; ok {
		c.updated[id] = time.Now()
		return s
	}
	s := &Session{ID: id, Slots: make(map[string]any)}
	c.sessions[id] = s
	c.updated[id] = time.Now()
	return s
}

func (c *ContextManager) Get(id string) (*Session, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.sessions[id]
	return s, ok
}

func (c *ContextManager) AddMessage(id, role, content string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.sessions[id]
	if !ok {
		s = &Session{ID: id, Slots: make(map[string]any)}
		c.sessions[id] = s
	}
	s.Messages = append(s.Messages, map[string]any{"role": role, "content": content})
	if len(s.Messages) > 40 {
		s.Messages = s.Messages[len(s.Messages)-40:]
	}
	c.updated[id] = time.Now()
}

func (c *ContextManager) Messages(id string, limit int) []map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.sessions[id]
	if !ok {
		return nil
	}
	msgs := s.Messages
	if limit > 0 && len(msgs) > limit {
		msgs = msgs[len(msgs)-limit:]
	}
	out := make([]map[string]any, len(msgs))
	copy(out, msgs)
	return out
}

func (c *ContextManager) Reset(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.sessions[id]; ok {
		s.Pending = false
		s.Missing = nil
		s.Slots = make(map[string]any)
	}
}

func (c *ContextManager) Summary(id string) map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.sessions[id]
	if !ok {
		return nil
	}
	return map[string]any{
		"sessionId": s.ID,
		"intent":    s.Intent,
		"agent":     s.Agent,
		"skill":     s.Skill,
		"slots":     s.Slots,
		"pending":   s.Pending,
		"missing":   s.Missing,
		"messages":  s.Messages,
	}
}
