package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/learning/api/internal/handler"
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

var configFile = flag.String("f", "app/learning/api/etc/learning.yaml", "the config file")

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
		// ===== 我的课程 =====
		{Method: http.MethodGet, Path: "/lessons/page", Handler: handler.LessonPage(db)},
		{Method: http.MethodGet, Path: "/lessons/now", Handler: handler.LessonNow(db)},
		{Method: http.MethodGet, Path: "/lessons/plans", Handler: handler.ListLessonPlan(db)},
		{Method: http.MethodPost, Path: "/lessons/plans", Handler: handler.SaveLessonPlan(db)},
		{Method: http.MethodGet, Path: "/lessons/:courseId", Handler: handler.LessonDetail(db)},
		{Method: http.MethodDelete, Path: "/lessons/:courseId", Handler: handler.DeleteLesson(db)},
		{Method: http.MethodGet, Path: "/lessons/:courseId/count", Handler: handler.LessonCount(db)},
		{Method: http.MethodGet, Path: "/lessons/:courseId/valid", Handler: handler.LessonValid(db)},
		// ===== 学习记录 =====
		{Method: http.MethodGet, Path: "/learning-records/course/:courseId", Handler: handler.QueryLearningRecord(db)},
		{Method: http.MethodPost, Path: "/learning-records", Handler: handler.SaveLearningRecord(db)},
		// ===== 笔记 =====
		{Method: http.MethodPost, Path: "/notes", Handler: handler.NoteCreate(db)},
		{Method: http.MethodGet, Path: "/notes/page", Handler: handler.NotePage(db)},
		{Method: http.MethodPut, Path: "/notes/:id", Handler: handler.NoteUpdate(db)},
		{Method: http.MethodDelete, Path: "/notes/:id", Handler: handler.NoteDelete(db)},
		// ===== 积分 / 榜单 / 签到 =====
		{Method: http.MethodGet, Path: "/points/today", Handler: handler.TodayPoints(db)},
		{Method: http.MethodGet, Path: "/boards", Handler: handler.BoardInfo(db)},
		{Method: http.MethodPost, Path: "/sign-records", Handler: handler.Sign(db)},
		{Method: http.MethodGet, Path: "/sign-records", Handler: handler.QuerySign(db)},
		// ===== 互动问答 =====
		{Method: http.MethodPost, Path: "/questions", Handler: handler.InteractionQuestionCreate(db)},
		{Method: http.MethodGet, Path: "/questions/page", Handler: handler.InteractionQuestionPage(db)},
		{Method: http.MethodGet, Path: "/questions/:id", Handler: handler.InteractionQuestionDetail(db)},
		{Method: http.MethodPost, Path: "/replies", Handler: handler.InteractionReplyCreate(db)},
		{Method: http.MethodGet, Path: "/replies/page", Handler: handler.InteractionReplyPage(db)},
	})

	fmt.Printf("learning API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/learning"},
		})
	}

	server.Start()
}
