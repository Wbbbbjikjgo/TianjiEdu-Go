package svc

import (
	"tjxt/app/user/api/internal/config"
	pbAuth "tjxt/rpc/auth"
	pbCourse "tjxt/rpc/course"
	pbTrade "tjxt/rpc/trade"
	pb "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"tjxt/common/rpcmeta"
)

type ServiceContext struct {
	Config    config.Config
	DB        *gorm.DB
	UserRpc   pb.UserServiceClient
	TradeRpc  pbTrade.TradeServiceClient
	CourseRpc pbCourse.CourseServiceClient
	AuthRpc   pbAuth.AuthServiceClient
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

	if c.UserRpc.Target != "" {
		if client, err := newRpcClient(c.UserRpc.Target); err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			ctx.UserRpc = pb.NewUserServiceClient(client.Conn())
		}
	}
	if c.TradeRpc.Target != "" {
		if client, err := newRpcClient(c.TradeRpc.Target); err != nil {
			logx.Errorf("连接 Trade RPC 失败: %v", err)
		} else {
			ctx.TradeRpc = pbTrade.NewTradeServiceClient(client.Conn())
		}
	}
	if c.CourseRpc.Target != "" {
		if client, err := newRpcClient(c.CourseRpc.Target); err != nil {
			logx.Errorf("连接 Course RPC 失败: %v", err)
		} else {
			ctx.CourseRpc = pbCourse.NewCourseServiceClient(client.Conn())
		}
	}
	if c.AuthRpc.Target != "" {
		if client, err := newRpcClient(c.AuthRpc.Target); err != nil {
			logx.Errorf("连接 Auth RPC 失败: %v", err)
		} else {
			ctx.AuthRpc = pbAuth.NewAuthServiceClient(client.Conn())
		}
	}

	return ctx
}

func newRpcClient(target string) (zrpc.Client, error) {
	return zrpc.NewClient(zrpc.RpcClientConf{Target: target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor))
}
