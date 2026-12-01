package main

import (
	"flag"
	"fmt"

	"tjxt/app/message/rpc/internal/config"
	"tjxt/app/message/rpc/internal/logic"
	"tjxt/app/message/rpc/internal/svc"
	pb "tjxt/rpc/message"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"tjxt/common/rpcmeta"
)

var configFile = flag.String("f", "app/message/rpc/etc/message.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterMessageServiceServer(grpcServer, logic.NewMessageServiceServer(ctx))
		reflection.Register(grpcServer)
	})
	server.AddUnaryInterceptors(rpcmeta.UnaryServerInterceptor)
	defer server.Stop()

	fmt.Printf("Message RPC服务启动在端口 %s\n", c.ListenOn)

	server.Start()
}
