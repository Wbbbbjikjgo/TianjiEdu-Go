package svc

import (
	"tjxt/app/user/api/internal/config"
	pb "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config  config.Config
	DB      *gorm.DB
	UserRpc pb.UserServiceClient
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

	// 连接 user-rpc，后续 handler 通过 ctx.UserRpc 调用远程 gRPC 方法
	if c.UserRpc.Target != "" {
		client, err := zrpc.NewClient(zrpc.RpcClientConf{
			Target:   c.UserRpc.Target,
			NonBlock: true,
		})
		if err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			ctx.UserRpc = pb.NewUserServiceClient(client.Conn())
		}
	}

	return ctx
}
