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
	// 依赖的其它模块 RPC（跨模块数据通过 gRPC 获取，而不是直接查对方的库）
	TradeRpc struct {
		Target string
	}
	UserRpc struct {
		Target string
	}
	// 学习人数通过 Learning RPC 获取（对齐 Java CourseServiceImpl 调用 LearningClient）
	LearningRpc struct {
		Target string
	}
	// 目录题目总分通过 Exam RPC 获取（对齐 Java 调用 ExamClient）
	ExamRpc struct {
		Target string
	}
}
