package nacos

import (
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
)

// NacosConfig Nacos 连接配置
type NacosConfig struct {
	Host        string `json:",optional"`
	Port        uint64 `json:",optional"`
	NamespaceID string `json:",optional"`
	Group       string `json:",optional"`
	Username    string `json:",optional"`
	Password    string `json:",optional"`
	LogDir      string `json:",optional"`
	CacheDir    string `json:",optional"`
	LogLevel    string `json:",optional"`
}

// DefaultNacosConfig 返回默认 Nacos 配置
func DefaultNacosConfig() NacosConfig {
	return NacosConfig{
		Host:     "localhost",
		Port:     8848,
		Group:    "DEFAULT_GROUP",
		Username: "nacos",
		Password: "nacos",
		LogDir:   "/tmp/nacos/log",
		CacheDir: "/tmp/nacos/cache",
		LogLevel: "info",
	}
}

// NewNamingClient 创建 Nacos NamingClient（服务注册/发现）
func NewNamingClient(c NacosConfig) (naming_client.INamingClient, error) {
	if c.Host == "" {
		c = DefaultNacosConfig()
	}

	serverConfigs := []constant.ServerConfig{
		*constant.NewServerConfig(c.Host, c.Port),
	}

	opts := []constant.ClientOption{
		constant.WithNamespaceId(c.NamespaceID),
		constant.WithTimeoutMs(5000),
		constant.WithNotLoadCacheAtStart(true),
	}

	if c.LogDir != "" {
		opts = append(opts, constant.WithLogDir(c.LogDir))
	}
	if c.CacheDir != "" {
		opts = append(opts, constant.WithCacheDir(c.CacheDir))
	}
	if c.LogLevel != "" {
		opts = append(opts, constant.WithLogLevel(c.LogLevel))
	}
	if c.Username != "" {
		opts = append(opts, constant.WithUsername(c.Username))
	}
	if c.Password != "" {
		opts = append(opts, constant.WithPassword(c.Password))
	}

	clientConfig := *constant.NewClientConfig(opts...)

	return clients.NewNamingClient(vo.NacosClientParam{
		ClientConfig:  &clientConfig,
		ServerConfigs: serverConfigs,
	})
}
