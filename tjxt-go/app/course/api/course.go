package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/course/api/internal/config"
	"tjxt/app/course/api/internal/handler"
	"tjxt/app/course/api/internal/svc"
	"tjxt/common/core/response"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/course/api/etc/course.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	// 课程接口
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/courses/baseInfo/:id", Handler: handler.GetCourseBaseInfo(ctx)},
		{Method: http.MethodPost, Path: "/courses/baseInfo/save", Handler: handler.SaveCourseBaseInfo(ctx)},
		{Method: http.MethodPost, Path: "/courses/upShelf", Handler: handler.UpShelfCourse(ctx)},
		{Method: http.MethodPost, Path: "/courses/downShelf", Handler: handler.DownShelfCourse(ctx)},
		{Method: http.MethodDelete, Path: "/courses/delete/:id", Handler: handler.DeleteCourse(ctx)},
		{Method: http.MethodGet, Path: "/courses/page", Handler: handler.CoursePage(ctx)},
		{Method: http.MethodGet, Path: "/courses/checkName", Handler: handler.CheckCourseName(ctx)},
		{Method: http.MethodGet, Path: "/courses/catas/:id", Handler: handler.GetCourseCatalogs(ctx)},
		{Method: http.MethodPost, Path: "/courses/catas/save/:id/:step", Handler: handler.SaveCatalogues(ctx)},
		{Method: http.MethodGet, Path: "/courses/teachers/:id", Handler: handler.GetCourseTeachers(ctx)},
		{Method: http.MethodPost, Path: "/courses/teachers/save", Handler: handler.SaveCourseTeachers(ctx)},
		{Method: http.MethodPost, Path: "/courses/subjects/save/:id", Handler: handler.SaveCourseSubjects(ctx)},
		{Method: http.MethodGet, Path: "/courses/subjects/get/:id", Handler: handler.GetCourseSubjects(ctx)},
		{Method: http.MethodGet, Path: "/courses/simpleInfo/list", Handler: handler.CourseSimpleInfoList(ctx)},
		{Method: http.MethodGet, Path: "/courses/catas/index/list/:id", Handler: handler.CatalogueIndexList(ctx)},
		{Method: http.MethodGet, Path: "/courses/checkBeforeUpShelf/:id", Handler: handler.CheckBeforeUpShelf(ctx)},
		{Method: http.MethodPost, Path: "/courses/media/save/:id", Handler: handler.SaveCourseMedia(ctx)},
		{Method: http.MethodGet, Path: "/health", Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) }},
	})

	// 分类接口
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/categorys/list", Handler: handler.CategoryList(ctx)},
		{Method: http.MethodPost, Path: "/categorys/add", Handler: handler.AddCategory(ctx)},
		{Method: http.MethodDelete, Path: "/categorys/:id", Handler: handler.DeleteCategory(ctx)},
		{Method: http.MethodPut, Path: "/categorys/update", Handler: handler.UpdateCategory(ctx)},
		{Method: http.MethodGet, Path: "/categorys/all", Handler: handler.GetAllCategories(ctx)},
		{Method: http.MethodGet, Path: "/categorys/getAllOfOneLevel", Handler: handler.GetAllOfOneLevel(ctx)},
	})

	// 章节目录接口
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/catalogues/batchQuery", Handler: handler.BatchQueryCatalogue(ctx)},
	})

	fmt.Printf("Course API服务启动在端口 %d\n", c.Port)

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/course"},
		})
	}

	server.Start()
}
