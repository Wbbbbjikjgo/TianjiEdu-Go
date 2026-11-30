package config

import (
	"github.com/zeromicro/go-zero/zrpc"
	"tjxt/pkg/nacos"
)

type Config struct {
	zrpc.RpcServerConf
	Nacos nacos.NacosConfig
	AI    struct {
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
