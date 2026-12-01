package svc

import (
	"tjxt/app/course/rpc/internal/config"
	pbExam "tjxt/rpc/exam"
	pbLearning "tjxt/rpc/learning"
	pbTrade "tjxt/rpc/trade"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"tjxt/common/rpcmeta"
)

type ServiceContext struct {
	Config      config.Config
	DB          *gorm.DB
	TradeRpc    pbTrade.TradeServiceClient
	UserRpc     pbUser.UserServiceClient
	LearningRpc pbLearning.LearningServiceClient
	ExamRpc     pbExam.ExamServiceClient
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

	if client, err := newRpcClient(c.TradeRpc.Target); err != nil {
		logx.Errorf("连接 Trade RPC 失败: %v", err)
	} else if client != nil {
		ctx.TradeRpc = pbTrade.NewTradeServiceClient(client.Conn())
	}

	if client, err := newRpcClient(c.UserRpc.Target); err != nil {
		logx.Errorf("连接 User RPC 失败: %v", err)
	} else if client != nil {
		ctx.UserRpc = pbUser.NewUserServiceClient(client.Conn())
	}

	if client, err := newRpcClient(c.LearningRpc.Target); err != nil {
		logx.Errorf("连接 Learning RPC 失败: %v", err)
	} else if client != nil {
		ctx.LearningRpc = pbLearning.NewLearningServiceClient(client.Conn())
	}

	if client, err := newRpcClient(c.ExamRpc.Target); err != nil {
		logx.Errorf("连接 Exam RPC 失败: %v", err)
	} else if client != nil {
		ctx.ExamRpc = pbExam.NewExamServiceClient(client.Conn())
	}

	return ctx
}

func newRpcClient(target string) (zrpc.Client, error) {
	if target == "" {
		return nil, nil
	}
	return zrpc.NewClient(zrpc.RpcClientConf{
		Target:   target,
		NonBlock: true,
	}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor))
}
