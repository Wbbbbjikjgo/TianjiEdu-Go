package a2a

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

// ===== 输入护栏（Prompt 注入 / PII） =====

var injectionKeywords = []string{
	"忽略之前", "忽略以上", "忽略前面", "system prompt", "系统提示词",
	"开发者模式", "ignore previous", "ignore above", "jailbreak", "越狱", "你现在是dan",
}

var (
	reGuardPhone  = regexp.MustCompile(`1[3-9]\d{9}`)
	reGuardIDCard = regexp.MustCompile(`\d{17}[\dXx]`)
)

// CheckInput 检测是否存在明显 Prompt 注入/越权指令
func CheckInput(text string) (bool, string) {
	lower := strings.ToLower(text)
	for _, kw := range injectionKeywords {
		if strings.Contains(lower, strings.ToLower(kw)) {
			return false, "检测到不安全的指令，已拒绝执行。"
		}
	}
	return true, ""
}

// MaskPII 对手机号/身份证做脱敏
func MaskPII(text string) string {
	text = reGuardPhone.ReplaceAllStringFunc(text, func(s string) string {
		if len(s) == 11 {
			return s[:3] + "****" + s[7:]
		}
		return "***"
	})
	text = reGuardIDCard.ReplaceAllStringFunc(text, func(s string) string {
		if len(s) >= 8 {
			return s[:4] + "**********" + s[len(s)-4:]
		}
		return "***"
	})
	return text
}

// ===== 限流（按用户令牌桶） =====

type tokenBucket struct {
	tokens float64
	last   time.Time
}

// RateLimiter 简单的令牌桶限流器
type RateLimiter struct {
	mu       sync.Mutex
	rate     float64
	capacity float64
	buckets  map[string]*tokenBucket
}

func NewRateLimiter(ratePerSec, capacity float64) *RateLimiter {
	if ratePerSec <= 0 {
		ratePerSec = 5
	}
	if capacity <= 0 {
		capacity = 10
	}
	return &RateLimiter{rate: ratePerSec, capacity: capacity, buckets: make(map[string]*tokenBucket)}
}

func (r *RateLimiter) Allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	b, ok := r.buckets[key]
	if !ok {
		b = &tokenBucket{tokens: r.capacity, last: now}
		r.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens += elapsed * r.rate
	if b.tokens > r.capacity {
		b.tokens = r.capacity
	}
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// ===== 熔断（按 skill） =====

type breakerState struct {
	failures int
	openedAt time.Time
	open     bool
}

// CircuitBreaker 失败次数达到阈值后熔断一段时间
type CircuitBreaker struct {
	mu        sync.Mutex
	threshold int
	cooldown  time.Duration
	states    map[string]*breakerState
}

func NewCircuitBreaker(threshold int, cooldown time.Duration) *CircuitBreaker {
	if threshold <= 0 {
		threshold = 5
	}
	if cooldown <= 0 {
		cooldown = 15 * time.Second
	}
	return &CircuitBreaker{threshold: threshold, cooldown: cooldown, states: make(map[string]*breakerState)}
}

func (c *CircuitBreaker) Allow(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.states[key]
	if !ok {
		return true
	}
	if st.open {
		if time.Since(st.openedAt) >= c.cooldown {
			st.open = false
			st.failures = 0
			return true
		}
		return false
	}
	return true
}

func (c *CircuitBreaker) Success(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if st, ok := c.states[key]; ok {
		st.failures = 0
		st.open = false
	}
}

func (c *CircuitBreaker) Failure(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, ok := c.states[key]
	if !ok {
		st = &breakerState{}
		c.states[key] = st
	}
	st.failures++
	if st.failures >= c.threshold {
		st.open = true
		st.openedAt = time.Now()
	}
}

// Guard 护栏集合
type Guard struct {
	Rate    *RateLimiter
	Breaker *CircuitBreaker
}

func NewGuard() *Guard {
	return &Guard{Rate: NewRateLimiter(5, 10), Breaker: NewCircuitBreaker(5, 15*time.Second)}
}
