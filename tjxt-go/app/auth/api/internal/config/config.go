package config

import (
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Nacos nacos.NacosConfig
	Auth  struct {
		AccessSecret string
		AccessExpire int64
	}
	MySQL struct {
		DataSource string
	}
	UserDB struct {
		DataSource string
	}
	// 依赖的 User RPC：登录校验通过 gRPC 调用用户服务，而不是直接查用户库
	UserRpc struct {
		Target string
	}
	Redis struct {
		Host string
		Type string
		Pass string
		Key  string
	}
}
