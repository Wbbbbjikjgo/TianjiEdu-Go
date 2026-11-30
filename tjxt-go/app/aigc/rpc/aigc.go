package main

import (
	"flag"
	"fmt"

	"tjxt/app/aigc/rpc/internal/config"
	"tjxt/app/aigc/rpc/internal/logic"
	"tjxt/app/aigc/rpc/internal/svc"
	"tjxt/pkg/nacos"
	pb "tjxt/rpc/aigc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"tjxt/common/rpcmeta"
)

var configFile = flag.String("f", "app/aigc/rpc/etc/aigc-rpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	ctx := svc.NewServiceContext(c)
	server := logic.NewAigcServiceServer(ctx)

	// 启动gRPC服务
	svr := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterAigcServiceServer(grpcServer, server)
	})
	svr.AddUnaryInterceptors(rpcmeta.UnaryServerInterceptor)
	defer svr.Stop()

	fmt.Printf("AIGC RPC服务启动在端口 %s\n", c.ListenOn)
	logx.Infof("AIGC RPC服务启动在端口 %s", c.ListenOn)

	// 注册到 Nacos
	nc, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		fmt.Printf("创建 Nacos 客户端失败: %v\n", err)
	} else {
		nacos.RegisterAndDeregister(nc, nacos.RegisterParams{
			ServiceName: c.Name,
			Port:        9094,
			Group:       c.Nacos.Group,
			Metadata:    map[string]string{"type": "rpc"},
		})
	}

	svr.Start()
}
