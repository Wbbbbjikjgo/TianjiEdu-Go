package config

import (
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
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
	MySQL struct {
		DSN string
	}
	Redis struct {
		Host string
		Type string
		Pass string
	}
}
