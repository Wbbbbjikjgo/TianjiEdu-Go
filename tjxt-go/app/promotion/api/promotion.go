package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/common/middleware"

	"tjxt/app/promotion/api/internal/handler"
	"tjxt/common/core/response"
	"tjxt/pkg/nacos"
	pbCourse "tjxt/rpc/course"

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
	CourseRpc struct {
		Target string
	}
}

var configFile = flag.String("f", "app/promotion/api/etc/promotion.yaml", "the config file")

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
	deps := &handler.Deps{DB: db, CourseRpc: courseRpc}

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
	defer server.Stop()

	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) }},
		// ===== 优惠券管理 =====
		{Method: http.MethodPost, Path: "/coupons", Handler: handler.CreateCoupon(db)},
		{Method: http.MethodGet, Path: "/coupons/page", Handler: handler.CouponPage(db)},
		{Method: http.MethodGet, Path: "/coupons/list", Handler: handler.ListCoupons(db)},
		{Method: http.MethodGet, Path: "/coupons/:id", Handler: handler.CouponDetail(deps)},
		{Method: http.MethodPut, Path: "/coupons/:id/issue", Handler: handler.IssueCoupon(db)},
		{Method: http.MethodPut, Path: "/coupons/:id/pause", Handler: handler.PauseCoupon(db)},
		{Method: http.MethodDelete, Path: "/coupons/:id", Handler: handler.DeleteCoupon(db)},
		// ===== 用户优惠券 =====
		{Method: http.MethodPost, Path: "/user-coupons/:couponId/receive", Handler: handler.ReceiveCoupon(db)},
		{Method: http.MethodPost, Path: "/user-coupons/:code/exchange", Handler: handler.ExchangeCoupon(db)},
		{Method: http.MethodGet, Path: "/user-coupons/page", Handler: handler.UserCouponPage(db)},
		{Method: http.MethodPost, Path: "/user-coupons/available", Handler: handler.AvailableCoupons(db)},
		{Method: http.MethodPost, Path: "/user-coupons/discount", Handler: handler.DiscountCoupon(db)},
		{Method: http.MethodPut, Path: "/user-coupons/use", Handler: handler.UseCoupon(db)},
		{Method: http.MethodPut, Path: "/user-coupons/refund", Handler: handler.RefundCoupon(db)},
		{Method: http.MethodGet, Path: "/user-coupons/rules", Handler: handler.CouponRules(db)},
		// ===== 兑换码 =====
		{Method: http.MethodGet, Path: "/codes/page", Handler: handler.ExchangeCodePage(db)},
	})

	fmt.Printf("promotion API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/promotion"},
		})
	}

	server.Start()
}
