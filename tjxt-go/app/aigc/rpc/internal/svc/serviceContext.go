package svc

import (
	"net/http"
	"strings"

	"tjxt/app/aigc/rpc/internal/config"
)

// ServiceContext AIGC RPC 依赖。
//
// 这里刻意不再初始化 ChatModel / 自己定义 Agent：RPC 只是 aigc-api 的传输适配层，
// 真正的主 Agent（意图识别 + 补槽 + 工具编排）统一由 aigc-api 的对话入口提供。
type ServiceContext struct {
	Config     config.Config
	ApiBaseURL string
	HTTPClient *http.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	base := strings.TrimSpace(c.AigcApi.BaseURL)
	if base == "" {
		base = "http://localhost:8094"
	}
	return &ServiceContext{
		Config:     c,
		ApiBaseURL: strings.TrimRight(base, "/"),
		// 不设固定超时：非流式受 gRPC context deadline 约束，流式需要长连接。
		HTTPClient: &http.Client{},
	}
}
