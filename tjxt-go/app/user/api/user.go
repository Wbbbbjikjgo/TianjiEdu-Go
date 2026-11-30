package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/user/api/internal/config"
	"tjxt/app/user/api/internal/handler"
	"tjxt/app/user/api/internal/svc"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/user/api/etc/user.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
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
		{
			Method:  http.MethodGet,
			Path:    "/students/page",
			Handler: handler.StudentPage(ctx),
		},
		{
			Method:  http.MethodGet,
			Path:    "/teachers/page",
			Handler: handler.TeacherPage(ctx),
		},
		{
			Method:  http.MethodGet,
			Path:    "/staffs/page",
			Handler: handler.StaffPage(ctx),
		},
	})

	fmt.Printf("User API服务启动在端口 %d\n", c.Port)

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/user"},
		})
	}

	server.Start()
}
