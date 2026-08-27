package config

import (
	"github.com/zeromicro/go-zero/rest"
	"tjxt/pkg/nacos"
)

type Config struct {
	rest.RestConf
	Nacos nacos.NacosConfig
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}
	MySQL struct {
		DataSource string
	}
	UserDB struct {
		DataSource string
	}
	Redis struct {
		Host string
		Type string
		Pass string
		Key  string
	}
}
