package config

import (
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	Nacos nacos.NacosConfig
	MySQL struct {
		DataSource string
	}
	// 出题人姓名通过 User RPC 获取（对齐 Java ExamClient 调用 UserClient）
	UserRpc struct {
		Target string
	}
}
