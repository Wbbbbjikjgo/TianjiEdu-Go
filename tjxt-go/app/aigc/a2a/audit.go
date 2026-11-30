package a2a

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// AuditRecord 工具调用审计记录
type AuditRecord struct {
	Time           string         `json:"time"`
	ConversationID string         `json:"conversationId"`
	UserID         int64          `json:"userId"`
	Agent          string         `json:"agent"`
	Skill          string         `json:"skill"`
	Sensitive      bool           `json:"sensitive"`
	Params         map[string]any `json:"params"`
	Success        bool           `json:"success"`
	LatencyMS      int64          `json:"latencyMs"`
	Error          string         `json:"error,omitempty"`
}

// Audit 审计与指标（内存环形缓冲 + 计数）
type Audit struct {
	mu       sync.Mutex
	max      int
	records  []AuditRecord
	total    int64
	errors   int64
	perAgent map[string]int64
	perSkill map[string]int64
}

func NewAudit(max int) *Audit {
	if max <= 0 {
		max = 500
	}
	return &Audit{max: max, perAgent: map[string]int64{}, perSkill: map[string]int64{}}
}

func (a *Audit) Record(rec AuditRecord) {
	rec.Status()
	a.mu.Lock()
	defer a.mu.Unlock()
	rec.Params = maskParams(rec.Params)
	a.records = append([]AuditRecord{rec}, a.records...)
	if len(a.records) > a.max {
		a.records = a.records[:a.max]
	}
	a.total++
	if !rec.Success {
		a.errors++
	}
	a.perAgent[rec.Agent]++
	a.perSkill[rec.Agent+"."+rec.Skill]++
}

func (r *AuditRecord) Status() {
	if r.Time == "" {
		r.Time = time.Now().Format(time.RFC3339)
	}
}

func (a *Audit) List(limit int) []AuditRecord {
	a.mu.Lock()
	defer a.mu.Unlock()
	if limit <= 0 || limit > len(a.records) {
		limit = len(a.records)
	}
	out := make([]AuditRecord, limit)
	copy(out, a.records[:limit])
	return out
}

func (a *Audit) Metrics() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	perAgent := make(map[string]int64, len(a.perAgent))
	for k, v := range a.perAgent {
		perAgent[k] = v
	}
	perSkill := make(map[string]int64, len(a.perSkill))
	for k, v := range a.perSkill {
		perSkill[k] = v
	}
	return map[string]any{
		"total":    a.total,
		"errors":   a.errors,
		"perAgent": perAgent,
		"perSkill": perSkill,
	}
}

func maskParams(params map[string]any) map[string]any {
	if params == nil {
		return nil
	}
	out := make(map[string]any, len(params))
	for k, v := range params {
		lower := strings.ToLower(k)
		if strings.Contains(lower, "phone") || strings.Contains(lower, "password") ||
			strings.Contains(lower, "token") || strings.Contains(lower, "secret") ||
			strings.Contains(lower, "cellphone") {
			out[k] = "***"
			continue
		}
		out[k] = v
	}
	return out
}

// SortedKeys 工具函数（用于稳定输出）
func SortedKeys(m map[string]int64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
