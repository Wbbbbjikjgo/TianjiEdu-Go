package main

import (
	"flag"
	"fmt"

	"tjxt/app/user/rpc/internal/config"
	"tjxt/app/user/rpc/internal/logic"
	"tjxt/app/user/rpc/internal/svc"
	pb "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/user.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterUserServiceServer(grpcServer, logic.NewUserServiceServer(ctx))
		reflection.Register(grpcServer)
	})

	// 添加自定义服务
	ctx.AddService(service.NewService(func() error {
		return nil
	}))

	defer server.Stop()
	fmt.Printf("User RPC服务启动在端口 %s\n", c.ListenOn)
	server.Start()
}
