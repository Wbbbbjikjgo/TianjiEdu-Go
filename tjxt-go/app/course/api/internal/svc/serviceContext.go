package svc

import (
	"tjxt/app/course/api/internal/config"
	pbExam "tjxt/rpc/exam"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"tjxt/common/rpcmeta"
)

type ServiceContext struct {
	Config  config.Config
	DB      *gorm.DB
	ExamRpc pbExam.ExamServiceClient
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{})
	if err != nil {
		panic("MySQL连接失败: " + err.Error())
	}

	ctx := &ServiceContext{Config: c, DB: db}
	if c.ExamRpc.Target != "" {
		if client, err := zrpc.NewClient(zrpc.RpcClientConf{Target: c.ExamRpc.Target, NonBlock: true}, zrpc.WithUnaryClientInterceptor(rpcmeta.UnaryClientInterceptor)); err != nil {
			logx.Errorf("连接 Exam RPC 失败: %v", err)
		} else {
			ctx.ExamRpc = pbExam.NewExamServiceClient(client.Conn())
		}
	}
	return ctx
}
