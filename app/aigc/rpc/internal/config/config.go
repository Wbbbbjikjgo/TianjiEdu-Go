package config

import (
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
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
	Redis struct {
		Host string
		Type string
		Pass string
	}
}
