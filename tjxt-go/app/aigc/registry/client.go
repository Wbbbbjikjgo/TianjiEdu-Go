package registry

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Reporter Agent 注册 + 心跳客户端（对齐 SmartVoyage registry_client.py）
type Reporter struct {
	registryURL string
	reg         Registration
	interval    time.Duration
	stop        chan struct{}
	once        sync.Once
}

func NewReporter(registryURL string, reg Registration, interval time.Duration) *Reporter {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &Reporter{
		registryURL: strings.TrimRight(registryURL, "/"),
		reg:         reg,
		interval:    interval,
		stop:        make(chan struct{}),
	}
}

func (r *Reporter) Start() {
	go func() {
		r.report()
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				r.report()
			case <-r.stop:
				r.unregister()
				return
			}
		}
	}()
}

func (r *Reporter) Stop() { r.once.Do(func() { close(r.stop) }) }

func (r *Reporter) report() {
	if r.registryURL == "" {
		return
	}
	body, _ := json.Marshal(r.reg)
	resp, err := http.Post(r.registryURL+"/register", "application/json", bytes.NewReader(body))
	if err != nil {
		logx.Infof("注册 Agent %s 失败(稍后重试): %v", r.reg.Name, err)
		return
	}
	_ = resp.Body.Close()
}

func (r *Reporter) unregister() {
	if r.registryURL == "" {
		return
	}
	req, _ := http.NewRequest(http.MethodPost, r.registryURL+"/unregister/"+r.reg.Name, nil)
	if resp, err := http.DefaultClient.Do(req); err == nil {
		_ = resp.Body.Close()
	}
}
