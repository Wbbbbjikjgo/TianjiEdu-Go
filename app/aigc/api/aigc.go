package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/api/internal/handler"
	"tjxt/app/aigc/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/aigc.yaml", "the config file")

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
			Path:    "/chat/text",
			Handler: handler.NewChatHandler(ctx).Chat,
		},
		{
			Method:  http.MethodPost,
			Path:    "/chat/stream",
			Handler: handler.NewChatHandler(ctx).ChatStream,
		},
	})

	fmt.Printf("AIGC服务启动在端口 %d (Eino + DashScope)\n", c.Port)
	server.Start()
}
