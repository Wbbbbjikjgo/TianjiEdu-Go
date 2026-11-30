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
	// JWT 密钥文件（RS256），与 Java 原项目一致：auth 生成密钥并通过 /jwks 暴露公钥
	Jwt struct {
		KeyFile string `json:",optional"`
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
