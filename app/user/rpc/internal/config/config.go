package config

import (
	"github.com/zeromicro/go-zero/zrpc"
	"tjxt/pkg/nacos"
)

type Config struct {
	zrpc.RpcServerConf
	Nacos nacos.NacosConfig
	MySQL struct {
		DataSource string
	}
}
