package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/trade/api/internal/config"
	"tjxt/app/trade/api/internal/handler"
	"tjxt/app/trade/api/internal/svc"
	"tjxt/common/core/response"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/trade/api/etc/trade.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/carts", Handler: handler.AddToCart(ctx.DB)},
		{Method: http.MethodGet, Path: "/orders/prePlaceOrder", Handler: handler.PrePlaceOrder(ctx.DB)},
		{Method: http.MethodGet, Path: "/order-details/enrollNum", Handler: handler.CountEnrollNum(ctx.DB)},
		{Method: http.MethodGet, Path: "/order-details/course/:id", Handler: handler.CheckMyLesson(ctx.DB)},
		{Method: http.MethodGet, Path: "/health", Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) }},
	})

	fmt.Printf("Trade API服务启动在端口 %d\n", c.Port)

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/trade"},
		})
	}

	server.Start()
}
