package a2a

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const prefKeyPrefix = "tianji:a2a:pref:"

// PreferenceMemory 用户偏好记忆（借鉴 ERP-AGENT 的 preferences）
type PreferenceMemory struct {
	mu    sync.Mutex
	rdb   *redis.Client
	store map[int64]map[string]bool
	ttl   time.Duration
}

func NewPreferenceMemory(rdb *redis.Client) *PreferenceMemory {
	return &PreferenceMemory{rdb: rdb, store: make(map[int64]map[string]bool), ttl: 30 * 24 * time.Hour}
}

func (p *PreferenceMemory) key(userID int64) string {
	return prefKeyPrefix + intToString(userID)
}

// Update 从用户输入中抽取偏好标签并存储
func (p *PreferenceMemory) Update(userID int64, question string) {
	if userID <= 0 {
		return
	}
	tags := extractPreferences(question)
	if len(tags) == 0 {
		return
	}
	if p.rdb != nil {
		key := p.key(userID)
		args := make([]any, 0, len(tags))
		for _, t := range tags {
			args = append(args, t)
		}
		if err := p.rdb.SAdd(context.Background(), key, args...).Err(); err == nil {
			_ = p.rdb.Expire(context.Background(), key, p.ttl).Err()
			return
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	set, ok := p.store[userID]
	if !ok {
		set = make(map[string]bool)
		p.store[userID] = set
	}
	for _, t := range tags {
		set[t] = true
	}
}

// Recall 返回用户偏好的可读文本
func (p *PreferenceMemory) Recall(userID int64) string {
	if userID <= 0 {
		return ""
	}
	if p.rdb != nil {
		vals, err := p.rdb.SMembers(context.Background(), p.key(userID)).Result()
		if err == nil {
			return strings.Join(vals, "、")
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	set := p.store[userID]
	if len(set) == 0 {
		return ""
	}
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	return strings.Join(out, "、")
}

func extractPreferences(question string) []string {
	var tags []string
	lower := strings.ToLower(question)
	for _, kw := range techKeywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			tags = append(tags, kw)
		}
	}
	for _, kw := range []string{"免费", "入门", "进阶", "实战", "面试", "项目"} {
		if strings.Contains(question, kw) {
			tags = append(tags, kw)
		}
	}
	return dedupStrings(tags)
}

func dedupStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func intToString(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	buf := make([]byte, 0, 20)
	for v > 0 {
		buf = append(buf, byte('0'+v%10))
		v /= 10
	}
	if neg {
		buf = append(buf, '-')
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}
