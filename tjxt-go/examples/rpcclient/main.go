// Package main 演示：一个服务（或程序）如何调用其它模块的 gRPC 接口。
//
// 运行前先启动被调用的 RPC 服务，例如：
//
//	go run ./app/user/rpc       # 监听 9082
//	go run ./app/course/rpc     # 监听 9083
//
// 然后执行：
//
//	go run ./examples/rpcclient
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/zrpc"

	pbCourse "tjxt/rpc/course"
	pbUser "tjxt/rpc/user"
)

func main() {
	// 1) 组装 zrpc 客户端配置。Target 就是被调用 RPC 的地址。
	//    实际项目里通常从 yaml 读取（本项目的 user.yaml 里已有 UserRpc.Target），
	//    这里为了演示直接写死。NonBlock=true 表示不阻塞等待连接建立。
	userConf := zrpc.RpcClientConf{
		Target:   "localhost:9082",
		Timeout:  2000, // 毫秒
		NonBlock: true,
	}

	// 2) 创建 go-zero 客户端。MustNewClient 出错会直接 panic（panic 版本）。
	userCli := zrpc.MustNewClient(userConf)
	defer userCli.Conn().Close() // 服务关闭时释放连接

	// 3) 用生成的 pb 客户端包一层：
	//    Conn() 返回 *grpc.ClientConn，它实现了 grpc.ClientConnInterface，
	//    正好是 NewUserServiceClient 需要的参数。
	userClient := pbUser.NewUserServiceClient(userCli.Conn())

	// 4) 每次调用带上 context（可超时/取消），然后像调本地方法一样调用远程方法。
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	user, err := userClient.QueryUserById(ctx, &pbUser.UserIdReq{Id: 1})
	if err != nil {
		fmt.Printf("调用 User RPC 失败: %v\n", err)
	} else {
		fmt.Printf("用户: id=%d username=%s type=%d\n", user.Id, user.Username, user.Type)
	}

	// ===== 调用另一个模块（课程服务）=====
	courseConf := zrpc.RpcClientConf{
		Target:   "localhost:9083",
		Timeout:  2000,
		NonBlock: true,
	}
	courseCli := zrpc.MustNewClient(courseConf)
	defer courseCli.Conn().Close()

	courseClient := pbCourse.NewCourseServiceClient(courseCli.Conn())

	courseCtx, courseCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer courseCancel()

	courses, err := courseClient.GetSimpleInfoList(courseCtx, &pbCourse.CourseIdsReq{Ids: []int64{1, 2}})
	if err != nil {
		fmt.Printf("调用 Course RPC 失败: %v\n", err)
	} else {
		fmt.Printf("课程数量: %d\n", len(courses.Items))
		for _, c := range courses.Items {
			fmt.Printf("- id=%d name=%s price=%d\n", c.Id, c.Name, c.Price)
		}
	}
}
