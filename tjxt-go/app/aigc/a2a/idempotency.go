package a2a

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"
)

type idemEntry struct {
	status string
	result map[string]any
	exp    time.Time
}

// IdempotencyStore 有副作用工具的幂等执行（借鉴 ERP-AGENT）
type IdempotencyStore struct {
	mu   sync.Mutex
	ttl  time.Duration
	data map[string]*idemEntry
}

func NewIdempotencyStore(ttl time.Duration) *IdempotencyStore {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return &IdempotencyStore{ttl: ttl, data: make(map[string]*idemEntry)}
}

func computeIdemKey(tool string, params map[string]any) string {
	canonical, _ := json.Marshal(params)
	sum := sha256.Sum256([]byte(tool + ":" + string(canonical)))
	return hex.EncodeToString(sum[:])
}

// Begin 返回 (状态, 缓存结果)。状态：new | completed | in_progress | retry
func (s *IdempotencyStore) Begin(key string) (string, map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if e, ok := s.data[key]; ok {
		if now.After(e.exp) {
			delete(s.data, key)
		} else {
			switch e.status {
			case "completed":
				return "completed", e.result
			case "in_progress":
				return "in_progress", nil
			default:
				e.status = "in_progress"
				e.exp = now.Add(s.ttl)
				return "retry", nil
			}
		}
	}
	s.data[key] = &idemEntry{status: "in_progress", exp: now.Add(s.ttl)}
	return "new", nil
}

func (s *IdempotencyStore) Finish(key string, result map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.data[key]; ok {
		e.status = "completed"
		e.result = result
		e.exp = time.Now().Add(s.ttl)
	}
}

func (s *IdempotencyStore) Fail(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.data[key]; ok {
		e.status = "failed"
	}
}
