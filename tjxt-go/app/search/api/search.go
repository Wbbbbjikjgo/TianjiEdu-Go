package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/search/api/internal/handler"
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

var configFile = flag.String("f", "app/search/api/etc/search.yaml", "the config file")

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
		// ===== 课程搜索 =====
		{Method: http.MethodGet, Path: "/courses/portal", Handler: handler.CoursePortal(db)},
		{Method: http.MethodGet, Path: "/courses/name", Handler: handler.CourseByName(db)},
		{Method: http.MethodPost, Path: "/courses/up", Handler: handler.CourseUp(db)},
		{Method: http.MethodPost, Path: "/courses/down", Handler: handler.CourseDown(db)},
		// ===== 兴趣 =====
		{Method: http.MethodPost, Path: "/interests", Handler: handler.SaveInterests(db)},
		{Method: http.MethodGet, Path: "/interests", Handler: handler.GetInterests(db)},
		{Method: http.MethodGet, Path: "/interests/:id/courses", Handler: handler.CoursesByInterest(db)},
		// ===== 推荐 =====
		{Method: http.MethodGet, Path: "/recommend/best", Handler: handler.RecommendBest(db)},
		{Method: http.MethodGet, Path: "/recommend/new", Handler: handler.RecommendNew(db)},
		{Method: http.MethodGet, Path: "/recommend/free", Handler: handler.RecommendFree(db)},
	})

	fmt.Printf("search API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/search"},
		})
	}

	server.Start()
}
