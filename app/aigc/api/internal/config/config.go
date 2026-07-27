package config

import (
	"github.com/zeromicro/go-zero/rest"
	"tjxt/pkg/nacos"
)

type Config struct {
	rest.RestConf
	Nacos nacos.NacosConfig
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
	// MCP外部技能服务器（可选）name -> endpoint
	MCP map[string]string `json:",optional"`
	// Skill数据目录（.md技能文件存储位置）
	SkillDataDir string `json:",optional"`
}
