package main

import (
	"flag"
	"fmt"

	"tjxt/app/trade/rpc/internal/config"
	"tjxt/app/trade/rpc/internal/logic"
	"tjxt/app/trade/rpc/internal/svc"
	pb "tjxt/rpc/trade"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"tjxt/common/rpcmeta"
)

var configFile = flag.String("f", "app/trade/rpc/etc/trade.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterTradeServiceServer(grpcServer, logic.NewTradeServiceServer(ctx))
		reflection.Register(grpcServer)
	})
	server.AddUnaryInterceptors(rpcmeta.UnaryServerInterceptor)
	defer server.Stop()

	fmt.Printf("Trade RPC服务启动在端口 %s\n", c.ListenOn)

	server.Start()
}
