package svc

import (
	"tjxt/app/trade/rpc/internal/config"
	pbCourse "tjxt/rpc/course"
	pbPromotion "tjxt/rpc/promotion"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"tjxt/common/rpcmeta"
)

type ServiceContext struct {
	Config       config.Config
	DB           *gorm.DB
	CourseRpc    pbCourse.CourseServiceClient
	PromotionRpc pbPromotion.PromotionServiceClient
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{})
	if err != nil {
		panic("MySQL连接失败: " + err.Error())
	}

	ctx := &ServiceContext{
		Config: c,
		DB:     db,
	}

	if c.CourseRpc.Target != "" {
		client, err := zrpc.NewClient(zrpc.RpcClientConf{
			Target:   c.CourseRpc.Target,
			NonBlock: true,
		}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor))
		if err != nil {
			logx.Errorf("连接 Course RPC 失败: %v", err)
		} else {
			ctx.CourseRpc = pbCourse.NewCourseServiceClient(client.Conn())
		}
	}

	if c.PromotionRpc.Target != "" {
		client, err := zrpc.NewClient(zrpc.RpcClientConf{
			Target:   c.PromotionRpc.Target,
			NonBlock: true,
		}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor))
		if err != nil {
			logx.Errorf("连接 Promotion RPC 失败: %v", err)
		} else {
			ctx.PromotionRpc = pbPromotion.NewPromotionServiceClient(client.Conn())
		}
	}

	return ctx
}
