package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/app/learning/api/internal/handler"
	"tjxt/common/core/response"
	"tjxt/common/middleware"
	"tjxt/pkg/nacos"
	pbAigc "tjxt/rpc/aigc"
	pbCourse "tjxt/rpc/course"
	pbRemark "tjxt/rpc/remark"
	pbSearch "tjxt/rpc/search"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"tjxt/common/rpcmeta"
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
	// 依赖的其它模块 RPC（用于补充课程名/用户昵称/点赞）
	CourseRpc struct {
		Target string
	}
	UserRpc struct {
		Target string
	}
	RemarkRpc struct {
		Target string
	}
	// 问答自动回答通过 Aigc RPC
	Aigc struct {
		Target string
		UserId int64 `json:",default=9999"`
	}
	SearchRpc struct {
		Target string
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

	var courseRpc pbCourse.CourseServiceClient
	if c.CourseRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.CourseRpc.Target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor)); err != nil {
			logx.Errorf("连接 Course RPC 失败: %v", err)
		} else {
			courseRpc = pbCourse.NewCourseServiceClient(cli.Conn())
		}
	}
	var userRpc pbUser.UserServiceClient
	if c.UserRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.UserRpc.Target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor)); err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			userRpc = pbUser.NewUserServiceClient(cli.Conn())
		}
	}
	var remarkRpc pbRemark.RemarkServiceClient
	if c.RemarkRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.RemarkRpc.Target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor)); err != nil {
			logx.Errorf("连接 Remark RPC 失败: %v", err)
		} else {
			remarkRpc = pbRemark.NewRemarkServiceClient(cli.Conn())
		}
	}

	var aigcRpc pbAigc.AigcServiceClient
	if c.Aigc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.Aigc.Target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor)); err != nil {
			logx.Errorf("连接 Aigc RPC 失败: %v", err)
		} else {
			aigcRpc = pbAigc.NewAigcServiceClient(cli.Conn())
		}
	}

	var searchRpc pbSearch.SearchServiceClient
	if c.SearchRpc.Target != "" {
		if cli, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.SearchRpc.Target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor)); err != nil {
			logx.Errorf("连接 Search RPC 失败: %v", err)
		} else {
			searchRpc = pbSearch.NewSearchServiceClient(cli.Conn())
		}
	}

	deps := &handler.Deps{
		DB: db, CourseRpc: courseRpc, UserRpc: userRpc, RemarkRpc: remarkRpc,
		AigcRpc: aigcRpc, SearchRpc: searchRpc, AiUserId: c.Aigc.UserId,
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
		{Method: http.MethodGet, Path: "/notes/page", Handler: handler.NotePage(deps)},
		{Method: http.MethodPost, Path: "/notes/gathers/:id", Handler: handler.NoteGather(db)},
		{Method: http.MethodDelete, Path: "/notes/gathers/:id", Handler: handler.NoteUngather(db)},
		{Method: http.MethodPut, Path: "/notes/:id", Handler: handler.NoteUpdate(db)},
		{Method: http.MethodDelete, Path: "/notes/:id", Handler: handler.NoteDelete(db)},
		// ===== 积分 / 榜单 / 签到 =====
		{Method: http.MethodGet, Path: "/points/today", Handler: handler.TodayPoints(db)},
		{Method: http.MethodGet, Path: "/boards", Handler: handler.BoardInfo(db)},
		{Method: http.MethodGet, Path: "/boards/seasons/list", Handler: handler.BoardSeasons(db)},
		{Method: http.MethodPost, Path: "/sign-records", Handler: handler.Sign(db)},
		{Method: http.MethodGet, Path: "/sign-records", Handler: handler.QuerySign(db)},
		// ===== 互动问答 =====
		{Method: http.MethodPost, Path: "/questions", Handler: handler.InteractionQuestionCreate(deps)},
		{Method: http.MethodGet, Path: "/questions/page", Handler: handler.InteractionQuestionPage(deps)},
		{Method: http.MethodGet, Path: "/questions/:id", Handler: handler.InteractionQuestionDetail(deps)},
		{Method: http.MethodPut, Path: "/questions/:id", Handler: handler.InteractionQuestionUpdate(db)},
		{Method: http.MethodDelete, Path: "/questions/:id", Handler: handler.InteractionQuestionDelete(db)},
		{Method: http.MethodPost, Path: "/replies", Handler: handler.InteractionReplyCreate(db)},
		{Method: http.MethodGet, Path: "/replies/page", Handler: handler.InteractionReplyPage(deps)},

		// ===== 管理端 =====
		{Method: http.MethodGet, Path: "/admin/notes/page", Handler: handler.NoteAdminPage(db)},
		{Method: http.MethodPut, Path: "/admin/notes/:id/hidden/:hidden", Handler: handler.NoteAdminHide(db)},
		{Method: http.MethodGet, Path: "/admin/questions/page", Handler: handler.InteractionQuestionAdminPage(db)},
		{Method: http.MethodPut, Path: "/admin/questions/:id/hidden/:hidden", Handler: handler.InteractionQuestionAdminHide(db)},
		{Method: http.MethodGet, Path: "/admin/replies/page", Handler: handler.InteractionReplyAdminPage(db)},
		{Method: http.MethodPut, Path: "/admin/replies/:id/hidden/:hidden", Handler: handler.InteractionReplyAdminHide(db)},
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
