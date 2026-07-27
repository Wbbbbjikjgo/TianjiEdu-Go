package nacos

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nacos-group/nacos-sdk-go/v2/clients/naming_client"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/zeromicro/go-zero/core/logx"
)

// RegisterParams 服务注册参数
type RegisterParams struct {
	ServiceName string
	IP          string
	Port        uint64
	Group       string
	Metadata    map[string]string
}

// RegisterAndDeregister 注册服务并监听退出信号自动注销
// 返回的函数用于手动注销
func RegisterAndDeregister(client naming_client.INamingClient, params RegisterParams) func() {
	ip := params.IP
	if ip == "" {
		ip = getLocalIP()
	}

	group := params.Group
	if group == "" {
		group = "DEFAULT_GROUP"
	}

	// 重试注册（Nacos 客户端 gRPC 连接建立需要时间，避免时序竞争）
	var success bool
	var err error
	for i := 0; i < 10; i++ {
		success, err = client.RegisterInstance(vo.RegisterInstanceParam{
			Ip:          ip,
			Port:        params.Port,
			ServiceName: params.ServiceName,
			GroupName:   group,
			Weight:      10,
			Enable:      true,
			Healthy:     true,
			Ephemeral:   true,
			Metadata:    params.Metadata,
		})
		if success && err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !success || err != nil {
		logx.Errorf("注册 Nacos 服务失败: %s, err: %v", params.ServiceName, err)
		return func() {}
	}
	logx.Infof("已注册到 Nacos: %s -> %s:%d", params.ServiceName, ip, params.Port)

	deregister := func() {
		_, err := client.DeregisterInstance(vo.DeregisterInstanceParam{
			Ip:          ip,
			Port:        params.Port,
			ServiceName: params.ServiceName,
			GroupName:   group,
			Ephemeral:   true,
		})
		if err != nil {
			logx.Errorf("注销 Nacos 服务失败: %s, err: %v", params.ServiceName, err)
		} else {
			logx.Infof("已从 Nacos 注销: %s", params.ServiceName)
		}
	}

	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		deregister()
	}()

	return deregister
}

// getLocalIP 获取本机对外 IP
func getLocalIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String()
}

// GetServiceAddress 获取服务的地址字符串
func GetServiceAddress(ip string, port uint64) string {
	return fmt.Sprintf("%s:%d", ip, port)
}
