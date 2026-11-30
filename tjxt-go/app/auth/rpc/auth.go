package main

import (
	"flag"
	"fmt"

	"tjxt/app/auth/rpc/internal/config"
	"tjxt/app/auth/rpc/internal/logic"
	"tjxt/app/auth/rpc/internal/svc"
	"tjxt/pkg/nacos"
	pb "tjxt/rpc/auth"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"tjxt/common/rpcmeta"
)

var configFile = flag.String("f", "app/auth/rpc/etc/auth.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterAuthServiceServer(grpcServer, logic.NewAuthServiceServer(ctx))
		reflection.Register(grpcServer)
	})
	server.AddUnaryInterceptors(rpcmeta.UnaryServerInterceptor)
	defer server.Stop()

	fmt.Printf("Auth RPC服务启动在端口 %s\n", c.ListenOn)

	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        9095,
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "rpc"},
		})
	}

	server.Start()
}
