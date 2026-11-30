package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/data/api/internal/handler"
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

var configFile = flag.String("f", "app/data/api/etc/data.yaml", "the config file")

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
		// ===== 看板 =====
		{Method: http.MethodGet, Path: "/data/board", Handler: handler.GetBoardData(db)},
		{Method: http.MethodPut, Path: "/data/board/set", Handler: handler.SetBoardData(db)},
		// ===== 今日数据 =====
		{Method: http.MethodGet, Path: "/data/today", Handler: handler.GetTodayData(db)},
		{Method: http.MethodPut, Path: "/data/today/set", Handler: handler.SetTodayData(db)},
		// ===== TOP10 =====
		{Method: http.MethodGet, Path: "/data/top10", Handler: handler.GetTop10(db)},
		{Method: http.MethodPut, Path: "/data/top10/set", Handler: handler.SetTop10(db)},
	})

	fmt.Printf("data API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/data"},
		})
	}

	server.Start()
}
