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
		Pass string
	}
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}
	UserRpc struct {
		Target string
	}
	// 学生已购课程数通过 Trade RPC；教师课程/课时数通过 Course RPC
	TradeRpc struct {
		Target string
	}
	CourseRpc struct {
		Target string
	}
	// 员工角色名通过 Auth RPC 获取
	AuthRpc struct {
		Target string
	}
}
