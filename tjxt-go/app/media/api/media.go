package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/media/api/internal/handler"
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

var configFile = flag.String("f", "app/media/api/etc/media.yaml", "the config file")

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
		// ===== 文件 =====
		{Method: http.MethodPost, Path: "/files", Handler: handler.UploadFile(db)},
		{Method: http.MethodGet, Path: "/files/:id", Handler: handler.GetFileInfo(db)},
		{Method: http.MethodDelete, Path: "/files/:id", Handler: handler.DeleteFile(db)},
		// ===== 媒资 =====
		{Method: http.MethodGet, Path: "/medias", Handler: handler.MediaPage(db)},
		{Method: http.MethodPost, Path: "/medias", Handler: handler.SaveMedia(db)},
		{Method: http.MethodGet, Path: "/medias/signature/upload", Handler: handler.MediaUploadSignature(db)},
		{Method: http.MethodGet, Path: "/medias/signature/play", Handler: handler.MediaPlaySignature(db)},
		{Method: http.MethodGet, Path: "/medias/signature/preview", Handler: handler.MediaPreviewSignature(db)},
		{Method: http.MethodDelete, Path: "/medias", Handler: handler.BatchDeleteMedia(db)},
		{Method: http.MethodDelete, Path: "/medias/:mediaId", Handler: handler.DeleteMedia(db)},
	})

	fmt.Printf("media API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/media"},
		})
	}

	server.Start()
}
