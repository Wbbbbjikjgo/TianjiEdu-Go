package core

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const sessionKeyPrefix = "tianji:a2a:session:"

// Session 会话上下文（多轮补槽用）
type Session struct {
	ID           string           `json:"id"`
	Intent       string           `json:"intent"`
	Agent        string           `json:"agent"`
	Skill        string           `json:"skill"`
	Slots        map[string]any   `json:"slots"`
	Missing      []string         `json:"missing"`
	Pending      bool             `json:"pending"`
	Confirmed    bool             `json:"confirmed"`    // 用户已确认敏感操作
	AwaitConfirm bool             `json:"awaitConfirm"` // 正在等待确认
	Question     string           `json:"question"`     // 当前任务原始问题（eino 断点恢复用）
	InterruptID  string           `json:"interruptId"`  // eino interrupt 的恢复 ID
	PendingTools []ToolIntent     `json:"pendingTools"` // 待补槽/待确认的工具计划
	Messages     []map[string]any `json:"messages"`
}

// ContextManager 会话上下文管理（内存 + 可选 Redis 持久化）
type ContextManager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	rdb      *redis.Client
	ttl      time.Duration
}

func NewContextManager() *ContextManager {
	return &ContextManager{sessions: make(map[string]*Session), ttl: 30 * time.Minute}
}

func NewRedisContextManager(rdb *redis.Client, ttl time.Duration) *ContextManager {
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	return &ContextManager{sessions: make(map[string]*Session), rdb: rdb, ttl: ttl}
}

func (c *ContextManager) key(id string) string { return sessionKeyPrefix + id }

func (c *ContextManager) persistLocked(s *Session) {
	if c.rdb == nil || s == nil {
		return
	}
	if data, err := json.Marshal(s); err == nil {
		_ = c.rdb.Set(context.Background(), c.key(s.ID), data, c.ttl).Err()
	}
}

func (c *ContextManager) GetOrCreate(id string) *Session {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.sessions[id]; ok {
		return s
	}
	if c.rdb != nil {
		if data, err := c.rdb.Get(context.Background(), c.key(id)).Bytes(); err == nil {
			var s Session
			if json.Unmarshal(data, &s) == nil {
				if s.Slots == nil {
					s.Slots = make(map[string]any)
				}
				c.sessions[id] = &s
				return &s
			}
		}
	}
	s := &Session{ID: id, Slots: make(map[string]any)}
	c.sessions[id] = s
	return s
}

func (c *ContextManager) Get(id string) (*Session, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.sessions[id]
	return s, ok
}

func (c *ContextManager) Save(s *Session) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.persistLocked(s)
}

func (c *ContextManager) AddMessage(id, role, content string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.sessions[id]
	if !ok {
		s = &Session{ID: id, Slots: make(map[string]any)}
		c.sessions[id] = s
	}
	s.Messages = append(s.Messages, map[string]any{"role": role, "content": content, "ts": time.Now().UnixMilli()})
	if len(s.Messages) > 40 {
		s.Messages = s.Messages[len(s.Messages)-40:]
	}
	c.persistLocked(s)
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
		s.Confirmed = false
		s.AwaitConfirm = false
		s.Question = ""
		s.InterruptID = ""
		s.PendingTools = nil
		s.Slots = make(map[string]any)
		c.persistLocked(s)
	}
}
