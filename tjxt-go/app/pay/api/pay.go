package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/pay/api/internal/handler"
	"tjxt/common/core/response"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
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

var configFile = flag.String("f", "app/pay/api/etc/pay.yaml", "the config file")

func main() {
	flag.Parse()

	var c Config
	conf.MustLoad(*configFile, &c)

	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{})
	if err != nil {
		panic("MySQL连接失败: " + err.Error())
	}

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
	defer server.Stop()

	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) }},
		// ===== 支付渠道 =====
		{Method: http.MethodGet, Path: "/pay-channels/list", Handler: handler.PayChannelList(db)},
		{Method: http.MethodPost, Path: "/pay-channels", Handler: handler.SavePayChannel(db)},
		{Method: http.MethodPut, Path: "/pay-channels/:id", Handler: handler.UpdatePayChannel(db)},
		// ===== 支付订单 =====
		{Method: http.MethodPost, Path: "/pay-orders", Handler: handler.CreatePayOrder(db)},
		{Method: http.MethodGet, Path: "/pay-orders/:bizOrderId/status", Handler: handler.PayOrderStatus(db)},
		// ===== 退款订单 =====
		{Method: http.MethodPost, Path: "/refund-orders", Handler: handler.CreateRefundOrder(db)},
		{Method: http.MethodGet, Path: "/refund-orders/:bizRefundOrderId/status", Handler: handler.RefundOrderStatus(db)},
		// ===== 回调（不包装）=====
		{Method: http.MethodPost, Path: "/notify/alipay", Handler: handler.Notify(db)},
		{Method: http.MethodPost, Path: "/notify/wechat", Handler: handler.Notify(db)},
		{Method: http.MethodPost, Path: "/notify/refund/wechat", Handler: handler.Notify(db)},
	})

	fmt.Printf("pay API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/pay"},
		})
	}

	server.Start()
}
