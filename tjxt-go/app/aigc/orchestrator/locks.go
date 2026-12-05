package orchestrator

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// convLocker 会话级锁：
//   - 进程内：keyed mutex，保证同一 convId 的请求串行，避免敏感操作被执行两次；
//   - 多实例：配置了 Redis 时再叠加一层分布式锁（SET NX + Lua 安全释放）。
type convLocker struct {
	mu      sync.Mutex
	entries map[string]*convLockEntry
	rdb     *redis.Client
	ttl     time.Duration
}

type convLockEntry struct {
	mu   sync.Mutex
	refs int
}

func newConvLocker(rdb *redis.Client) *convLocker {
	return &convLocker{entries: make(map[string]*convLockEntry), rdb: rdb, ttl: 2 * time.Minute}
}

func (l *convLocker) localEntry(key string) *convLockEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[key]
	if !ok {
		e = &convLockEntry{}
		l.entries[key] = e
	}
	e.refs++
	return e
}

func (l *convLocker) releaseLocal(key string, e *convLockEntry) {
	e.mu.Unlock()
	l.mu.Lock()
	e.refs--
	if e.refs <= 0 {
		delete(l.entries, key)
	}
	l.mu.Unlock()
}

// Lock 获取会话锁，返回释放函数。
func (l *convLocker) Lock(ctx context.Context, key string) func() {
	e := l.localEntry(key)
	e.mu.Lock()

	token := ""
	if l.rdb != nil {
		token = uuid.NewString()
		redisKey := "aigc:conv-lock:" + key
		deadline := time.Now().Add(5 * time.Second)
		acquired := false
		for {
			ok, err := l.rdb.SetNX(ctx, redisKey, token, l.ttl).Result()
			if err == nil && ok {
				acquired = true
				break
			}
			if time.Now().After(deadline) || ctx.Err() != nil {
				break
			}
			select {
			case <-ctx.Done():
			case <-time.After(100 * time.Millisecond):
			}
		}
		if !acquired {
			// 拿不到分布式锁不阻塞业务：退化为进程内串行（单实例仍安全），并记录 token 为空以便释放时跳过。
			token = ""
		}
	}

	return func() {
		if l.rdb != nil && token != "" {
			redisKey := "aigc:conv-lock:" + key
			_ = releaseConvLockScript.Run(context.Background(), l.rdb, []string{redisKey}, token).Err()
		}
		l.releaseLocal(key, e)
	}
}

// 只有 token 相同才删除，避免误删别人的锁。
var releaseConvLockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0
`)
