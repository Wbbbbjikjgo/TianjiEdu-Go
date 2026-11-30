package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/message/api/internal/handler"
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

var configFile = flag.String("f", "app/message/api/etc/message.yaml", "the config file")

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
		// ===== 短信 =====
		{Method: http.MethodPost, Path: "/sms/message", Handler: handler.SendSms(db)},
		// ===== 短信模板 =====
		{Method: http.MethodPost, Path: "/message-templates", Handler: handler.SaveMessageTemplate(db)},
		{Method: http.MethodGet, Path: "/message-templates", Handler: handler.PageMessageTemplate(db)},
		{Method: http.MethodPut, Path: "/message-templates/:id", Handler: handler.UpdateMessageTemplate(db)},
		{Method: http.MethodGet, Path: "/message-templates/:id", Handler: handler.DetailMessageTemplate(db)},
		// ===== 通知模板 =====
		{Method: http.MethodPost, Path: "/notice-templates", Handler: handler.SaveNoticeTemplate(db)},
		{Method: http.MethodGet, Path: "/notice-templates", Handler: handler.PageNoticeTemplate(db)},
		{Method: http.MethodPut, Path: "/notice-templates/:id", Handler: handler.UpdateNoticeTemplate(db)},
		{Method: http.MethodGet, Path: "/notice-templates/:id", Handler: handler.DetailNoticeTemplate(db)},
		// ===== 通知任务 =====
		{Method: http.MethodPost, Path: "/notice-tasks", Handler: handler.SaveNoticeTask(db)},
		{Method: http.MethodGet, Path: "/notice-tasks", Handler: handler.PageNoticeTask(db)},
		{Method: http.MethodPut, Path: "/notice-tasks/:id", Handler: handler.UpdateNoticeTask(db)},
		{Method: http.MethodGet, Path: "/notice-tasks/:id", Handler: handler.DetailNoticeTask(db)},
		// ===== 短信平台 =====
		{Method: http.MethodPost, Path: "/sms-platforms", Handler: handler.SaveSmsPlatform(db)},
		{Method: http.MethodGet, Path: "/sms-platforms", Handler: handler.PageSmsPlatform(db)},
		{Method: http.MethodPut, Path: "/sms-platforms/:id", Handler: handler.UpdateSmsPlatform(db)},
		{Method: http.MethodGet, Path: "/sms-platforms/:id", Handler: handler.DetailSmsPlatform(db)},
		// ===== 收件箱 =====
		{Method: http.MethodPost, Path: "/inboxes", Handler: handler.SaveInbox(db)},
		{Method: http.MethodGet, Path: "/inboxes", Handler: handler.PageInbox(db)},
	})

	fmt.Printf("message API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/message"},
		})
	}

	server.Start()
}
