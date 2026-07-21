package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	MySQL struct {
		DataSource string
	}
	Redis struct {
		Host string
		Type string
	}
}

var configFile = flag.String("f", "app/promotion/api/etc/promotion.yaml", "the config file")

func main() {
	flag.Parse()

	var c Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/health",
		Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) },
	})

	fmt.Printf("promotion API服务启动在端口 %d\n", c.Port)
	server.Start()
}
