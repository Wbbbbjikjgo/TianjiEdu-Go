package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/exam/api/internal/handler"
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

var configFile = flag.String("f", "app/exam/api/etc/exam.yaml", "the config file")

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
		// ===== 题目 =====
		{Method: http.MethodPost, Path: "/questions", Handler: handler.SaveQuestion(db)},
		{Method: http.MethodGet, Path: "/questions/page", Handler: handler.QuestionPage(db)},
		{Method: http.MethodGet, Path: "/questions/list", Handler: handler.QuestionList(db)},
		{Method: http.MethodGet, Path: "/questions/scores", Handler: handler.QuestionScores(db)},
		{Method: http.MethodGet, Path: "/questions/numOfTeacher", Handler: handler.QuestionNumOfTeacher(db)},
		{Method: http.MethodGet, Path: "/questions/listOfBiz", Handler: handler.QuestionListOfBiz(db)},
		{Method: http.MethodGet, Path: "/questions/checkName", Handler: handler.CheckQuestionName(db)},
		{Method: http.MethodGet, Path: "/questions/:id", Handler: handler.QuestionDetailById(db)},
		{Method: http.MethodPut, Path: "/questions/:id", Handler: handler.UpdateQuestion(db)},
		{Method: http.MethodDelete, Path: "/questions/:id", Handler: handler.DeleteQuestion(db)},
		// ===== 题目业务关联 =====
		{Method: http.MethodPost, Path: "/question-biz/list", Handler: handler.SaveQuestionBizBatch(db)},
		{Method: http.MethodGet, Path: "/question-biz/biz/list", Handler: handler.QueryQuestionBizList(db)},
		{Method: http.MethodGet, Path: "/question-biz/biz/:id", Handler: handler.QueryQuestionBizByBizId(db)},
		{Method: http.MethodGet, Path: "/question-biz/scores", Handler: handler.QueryQuestionBizScores(db)},
	})

	fmt.Printf("exam API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/exam"},
		})
	}

	server.Start()
}
