package main

import (
	"flag"
	"fmt"

	"tjxt/app/promotion/rpc/internal/config"
	"tjxt/app/promotion/rpc/internal/logic"
	"tjxt/app/promotion/rpc/internal/svc"
	pb "tjxt/rpc/promotion"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"tjxt/common/rpcmeta"
)

var configFile = flag.String("f", "app/promotion/rpc/etc/promotion.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterPromotionServiceServer(grpcServer, logic.NewPromotionServiceServer(ctx))
		reflection.Register(grpcServer)
	})
	server.AddUnaryInterceptors(rpcmeta.UnaryServerInterceptor)
	defer server.Stop()

	fmt.Printf("Promotion RPC服务启动在端口 %s\n", c.ListenOn)

	server.Start()
}
