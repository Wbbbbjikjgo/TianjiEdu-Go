package main

import (
	"flag"
	"fmt"

	"tjxt/app/learning/rpc/internal/config"
	"tjxt/app/learning/rpc/internal/logic"
	"tjxt/app/learning/rpc/internal/svc"
	pb "tjxt/rpc/learning"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"tjxt/common/rpcmeta"
)

var configFile = flag.String("f", "app/learning/rpc/etc/learning.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterLearningServiceServer(grpcServer, logic.NewLearningServiceServer(ctx))
		reflection.Register(grpcServer)
	})
	server.AddUnaryInterceptors(rpcmeta.UnaryServerInterceptor)
	defer server.Stop()

	fmt.Printf("Learning RPC服务启动在端口 %s\n", c.ListenOn)

	server.Start()
}
