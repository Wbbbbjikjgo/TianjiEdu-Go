package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/app/user/api/internal/config"
	"tjxt/app/user/api/internal/handler"
	"tjxt/app/user/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/user/api/etc/user.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	// 注册路由
	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users/login",
			Handler: handler.NewLoginHandler(ctx).Login,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/:id",
			Handler: handler.NewQueryUserHandler(ctx).QueryUser,
		},
	})

	fmt.Printf("User API服务启动在端口 %d\n", c.Port)
	server.Start()
}
