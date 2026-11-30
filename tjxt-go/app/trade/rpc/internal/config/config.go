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
	// 依赖的其它模块 RPC（课程信息通过 Course RPC 获取，而不是直接查课程库）
	CourseRpc struct {
		Target string
	}
	// 优惠计算通过 Promotion RPC 获取（对齐 Java TradeClient/PromotionClient）
	PromotionRpc struct {
		Target string
	}
}
