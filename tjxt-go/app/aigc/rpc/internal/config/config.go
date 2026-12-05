package config

import (
	"github.com/zeromicro/go-zero/zrpc"
	"tjxt/pkg/nacos"
)

type Config struct {
	zrpc.RpcServerConf
	Nacos nacos.NacosConfig
	// AigcApi 指向 aigc-api 的对话编排入口（与前端 /chat、/a2a/orchestrate 同一条链路）。
	// RPC 不再自己初始化 ChatModel/Agent，只做传输适配。
	AigcApi struct {
		BaseURL string `json:",default=http://localhost:8094"`
	} `json:",optional"`
	AI struct {
		DashScope struct {
			ApiKey string
			Model  string
		}
		DeepSeek struct {
			ApiKey  string
			BaseUrl string
			Model   string
		}
	}
	MongoDB struct {
		URI string
		DB  string
	}
}
