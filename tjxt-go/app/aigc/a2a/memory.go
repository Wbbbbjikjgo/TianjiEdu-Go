package a2a

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const memoryKeyPrefix = "tianji:a2a:memory:"

// LongTermMemory 会话长期记忆（Redis List，保留最近若干轮要点）
type LongTermMemory struct {
	mu    sync.Mutex
	rdb   *redis.Client
	store map[string][]string
	ttl   time.Duration
	max   int64
}

func NewLongTermMemory(rdb *redis.Client) *LongTermMemory {
	return &LongTermMemory{rdb: rdb, store: make(map[string][]string), ttl: 24 * time.Hour, max: 10}
}

func (m *LongTermMemory) key(conv string) string { return memoryKeyPrefix + conv }

// Recall 读取最近记忆（拼成文本）
func (m *LongTermMemory) Recall(ctx context.Context, conv string) string {
	if m.rdb != nil {
		items, err := m.rdb.LRange(ctx, m.key(conv), 0, -1).Result()
		if err == nil {
			return joinLines(items)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return joinLines(m.store[conv])
}

// Remember 追加一条记忆要点
func (m *LongTermMemory) Remember(ctx context.Context, conv, line string) {
	if line == "" {
		return
	}
	if m.rdb != nil {
		key := m.key(conv)
		if err := m.rdb.RPush(ctx, key, line).Err(); err == nil {
			_ = m.rdb.LTrim(ctx, key, -m.max, -1).Err()
			_ = m.rdb.Expire(ctx, key, m.ttl).Err()
			return
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	list := append(m.store[conv], line)
	if int64(len(list)) > m.max {
		list = list[int64(len(list))-m.max:]
	}
	m.store[conv] = list
}

func joinLines(items []string) string {
	out := ""
	for _, it := range items {
		if it == "" {
			continue
		}
		if out != "" {
			out += "\n"
		}
		out += "- " + it
	}
	return out
}
