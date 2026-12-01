package main

import (
	"flag"
	"fmt"

	"tjxt/app/search/rpc/internal/config"
	"tjxt/app/search/rpc/internal/logic"
	"tjxt/app/search/rpc/internal/svc"
	pb "tjxt/rpc/search"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"tjxt/common/rpcmeta"
)

var configFile = flag.String("f", "app/search/rpc/etc/search.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterSearchServiceServer(grpcServer, logic.NewSearchServiceServer(ctx))
		reflection.Register(grpcServer)
	})
	server.AddUnaryInterceptors(rpcmeta.UnaryServerInterceptor)
	defer server.Stop()

	fmt.Printf("Search RPC服务启动在端口 %s\n", c.ListenOn)

	server.Start()
}
