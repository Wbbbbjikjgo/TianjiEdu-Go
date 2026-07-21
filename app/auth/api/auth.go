package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/app/auth/api/internal/config"
	"tjxt/app/auth/api/internal/handler"
	"tjxt/app/auth/api/internal/svc"
	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/auth/api/etc/auth.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodGet,
			Path:    "/health",
			Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) },
		},
		{
			Method:  http.MethodPost,
			Path:    "/login",
			Handler: handler.Login(ctx, c.Auth.AccessSecret, c.Auth.AccessExpire),
		},
	})

	fmt.Printf("auth API服务启动在端口 %d\n", c.Port)
	server.Start()
}
