package main

import (
	"flag"
	"fmt"
	"net/http"

	"tjxt/app/trade/api/internal/config"
	"tjxt/app/trade/api/internal/handler"
	"tjxt/app/trade/api/internal/svc"
	"tjxt/common/core/response"
	"tjxt/common/middleware"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "app/trade/api/etc/trade.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	server.Use(middleware.UserInfo)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/health", Handler: func(w http.ResponseWriter, r *http.Request) { response.Ok(w, r) }},

		// ===== 购物车 =====
		{Method: http.MethodPost, Path: "/carts", Handler: handler.AddToCart(ctx.DB)},
		{Method: http.MethodGet, Path: "/carts", Handler: handler.CartList(ctx.DB)},
		{Method: http.MethodDelete, Path: "/carts", Handler: handler.ClearCart(ctx.DB)},
		{Method: http.MethodDelete, Path: "/carts/:id", Handler: handler.DeleteCart(ctx.DB)},

		// ===== 订单 =====
		{Method: http.MethodGet, Path: "/orders/page", Handler: handler.OrderPage(ctx.DB)},
		{Method: http.MethodGet, Path: "/orders/prePlaceOrder", Handler: handler.PrePlaceOrder(ctx.DB)},
		{Method: http.MethodPost, Path: "/orders/placeOrder", Handler: handler.PlaceOrder(ctx.DB)},
		{Method: http.MethodPost, Path: "/orders/freeCourse/:courseId", Handler: handler.FreeCourseEnroll(ctx.DB)},
		{Method: http.MethodGet, Path: "/orders/:id", Handler: handler.OrderDetailById(ctx.DB)},
		{Method: http.MethodGet, Path: "/orders/:id/status", Handler: handler.OrderStatus(ctx.DB)},
		{Method: http.MethodPut, Path: "/orders/:id/cancel", Handler: handler.CancelOrder(ctx.DB)},
		{Method: http.MethodDelete, Path: "/orders/:id", Handler: handler.DeleteOrder(ctx.DB)},

		// ===== 订单明细 =====
		{Method: http.MethodGet, Path: "/order-details/page", Handler: handler.OrderDetailPage(ctx.DB)},
		{Method: http.MethodGet, Path: "/order-details/enrollNum", Handler: handler.CountEnrollNum(ctx.DB)},
		{Method: http.MethodGet, Path: "/order-details/enrollCourse", Handler: handler.CountEnrollCourse(ctx.DB)},
		{Method: http.MethodGet, Path: "/order-details/purchaseInfo", Handler: handler.PurchaseInfo(ctx.DB)},
		{Method: http.MethodGet, Path: "/order-details/course/:id", Handler: handler.CheckMyLesson(ctx.DB)},
		{Method: http.MethodGet, Path: "/order-details/:id", Handler: handler.OrderDetailInfo(ctx.DB)},

		// ===== 退款申请 =====
		{Method: http.MethodPost, Path: "/refund-apply", Handler: handler.RefundApplyCreate(ctx.DB)},
		{Method: http.MethodPut, Path: "/refund-apply/approval", Handler: handler.RefundApplyApproval(ctx.DB)},
		{Method: http.MethodPut, Path: "/refund-apply/cancel", Handler: handler.RefundApplyCancel(ctx.DB)},
		{Method: http.MethodGet, Path: "/refund-apply/page", Handler: handler.RefundApplyPage(ctx.DB)},
		{Method: http.MethodGet, Path: "/refund-apply/next", Handler: handler.RefundApplyNext(ctx.DB)},
		{Method: http.MethodGet, Path: "/refund-apply/:id", Handler: handler.RefundApplyDetail(ctx.DB)},

		// ===== 支付 =====
		{Method: http.MethodPost, Path: "/pay/order", Handler: handler.PayOrder(ctx.DB)},
		{Method: http.MethodGet, Path: "/pay/channels", Handler: handler.PayChannels(ctx.DB)},
	})

	fmt.Printf("Trade API服务启动在端口 %d\n", c.Port)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        uint64(c.Port),
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "api", "prefix": "/trade"},
		})
	}

	server.Start()
}
