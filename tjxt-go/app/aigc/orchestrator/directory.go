package orchestrator

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"tjxt/app/aigc/registry"
)

// Directory Agent 发现：优先注册中心，失败回退静态 URL（对齐 agent_directory.py）
type Directory struct {
	registryURL string
	static      map[string]string

	mu       sync.Mutex
	cache    []registry.AgentEntry
	cachedAt time.Time
}

func NewDirectory(registryURL string, static map[string]string) *Directory {
	return &Directory{registryURL: strings.TrimRight(registryURL, "/"), static: static}
}

// List 返回在线 Agent 列表（注册中心优先，10s 缓存，失败回退静态）
func (d *Directory) List(ctx context.Context) []registry.AgentEntry {
	d.mu.Lock()
	if !d.cachedAt.IsZero() && time.Since(d.cachedAt) < 10*time.Second {
		cached := d.cache
		d.mu.Unlock()
		return cached
	}
	d.mu.Unlock()

	var entries []registry.AgentEntry
	if d.registryURL != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.registryURL+"/.well-known/agents", nil)
		if err == nil {
			if resp, err := http.DefaultClient.Do(req); err == nil {
				if resp.StatusCode == http.StatusOK {
					_ = json.NewDecoder(resp.Body).Decode(&entries)
				}
				_ = resp.Body.Close()
			}
		}
	}

	if len(entries) == 0 {
		entries = d.staticEntries()
	} else {
		for i := range entries {
			entries[i].Source = "registry"
		}
	}

	d.mu.Lock()
	d.cache = entries
	d.cachedAt = time.Now()
	d.mu.Unlock()
	return entries
}

func (d *Directory) staticEntries() []registry.AgentEntry {
	out := make([]registry.AgentEntry, 0, len(d.static))
	for key, url := range d.static {
		out = append(out, registry.AgentEntry{Name: key, URL: url, Source: "static"})
	}
	return out
}

// Resolve 把逻辑 agent key 解析成 A2A URL
func (d *Directory) Resolve(ctx context.Context, key string) (string, bool) {
	key = strings.ToLower(key)
	for _, e := range d.List(ctx) {
		if strings.Contains(strings.ToLower(e.Name), key) && e.URL != "" {
			return e.URL, true
		}
	}
	if url, ok := d.static[key]; ok {
		return url, true
	}
	return "", false
}
