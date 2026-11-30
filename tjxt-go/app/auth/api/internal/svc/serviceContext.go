package svc

import (
	"tjxt/app/auth/api/internal/config"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config  config.Config
	DB      *gorm.DB // tj_auth 数据库
	UserDB  *gorm.DB // tj_user 数据库（User RPC 未配置时的降级通道）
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

	// tj_user 仅用于 User RPC 未配置时的降级；正常走 user-rpc
	if c.UserDB.DataSource != "" {
		userDB, err := gorm.Open(mysql.Open(c.UserDB.DataSource), &gorm.Config{})
		if err != nil {
			logx.Errorf("UserDB连接失败: %v", err)
		} else {
			ctx.UserDB = userDB
		}
	}

	if c.UserRpc.Target != "" {
		client, err := zrpc.NewClient(zrpc.RpcClientConf{
			Target:   c.UserRpc.Target,
			NonBlock: true,
		})
		if err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			ctx.UserRpc = pbUser.NewUserServiceClient(client.Conn())
		}
	}

	return ctx
}
