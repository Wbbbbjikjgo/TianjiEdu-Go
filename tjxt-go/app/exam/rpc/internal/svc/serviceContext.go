package svc

import (
	"tjxt/app/exam/rpc/internal/config"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"tjxt/common/rpcmeta"
)

type ServiceContext struct {
	Config  config.Config
	DB      *gorm.DB
	UserRpc pbUser.UserServiceClient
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
		client, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.UserRpc.Target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor))
		if err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			ctx.UserRpc = pbUser.NewUserServiceClient(client.Conn())
		}
	}

	return ctx
}
