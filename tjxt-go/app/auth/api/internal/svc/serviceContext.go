package svc

import (
	"crypto/rsa"

	"tjxt/app/auth/api/internal/config"
	"tjxt/pkg/jwtauth"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"tjxt/common/rpcmeta"
)

type ServiceContext struct {
	Config     config.Config
	DB         *gorm.DB // tj_auth 数据库
	UserDB     *gorm.DB // tj_user 数据库（User RPC 未配置时的降级通道）
	UserRpc    pbUser.UserServiceClient
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{})
	if err != nil {
		panic("MySQL连接失败: " + err.Error())
	}

	keyFile := c.Jwt.KeyFile
	if keyFile == "" {
		keyFile = "keys/auth_rsa.pem"
	}
	privateKey, err := jwtauth.LoadOrCreateKeyPair(keyFile)
	if err != nil {
		panic("加载JWT密钥失败: " + err.Error())
	}

	ctx := &ServiceContext{
		Config:     c,
		DB:         db,
		PrivateKey: privateKey,
		PublicKey:  &privateKey.PublicKey,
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
		}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor))
		if err != nil {
			logx.Errorf("连接 User RPC 失败: %v", err)
		} else {
			ctx.UserRpc = pbUser.NewUserServiceClient(client.Conn())
		}
	}

	return ctx
}
