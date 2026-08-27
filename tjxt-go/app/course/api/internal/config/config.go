package config

import (
	"github.com/zeromicro/go-zero/rest"
	"tjxt/pkg/nacos"
)

type Config struct {
	rest.RestConf
	Nacos nacos.NacosConfig
	MySQL struct {
		DataSource string
	}
	Redis struct {
		Host string
		Type string
	}
}
