package config

import (
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	MySQL struct {
		DataSource string
	}
	Redis struct {
		Host string
		Type string
		Pass string
	}
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}
	UserRpc struct {
		Target string
	}
}
