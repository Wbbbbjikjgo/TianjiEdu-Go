// Command mcpd 把本系统某个后端模块的工具，以标准 MCP Server（stdio）对外提供。
//
// 用途：让 Claude Desktop / mcp 市场里的客户端，通过标准 MCP 协议调用天机学堂后端接口。
// 这与「加载外部市场 MCP」相反：这里是我们对外提供 MCP。
//
// 用法：
//
//	go run ./app/aigc/cmd/mcpd -module course            # 模拟数据模式
//	go run ./app/aigc/cmd/mcpd -module trade -mock=false -gateway http://localhost:10010
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"tjxt/app/aigc/a2a"
	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/mcp_servers"
)

func main() {
	module := flag.String("module", "course", "要暴露为 MCP 的后端模块：course/trade/user/learning/exam/promotion/remark/search/message/auth/pay/data/media")
	mock := flag.Bool("mock", true, "是否使用模拟数据（无需后端/API key）")
	gateway := flag.String("gateway", "http://localhost:10010", "真实模式下的后端网关地址")
	flag.Parse()

	exec := apitools.NewExecutor(*gateway, *mock)
	runtime := a2a.BuildRuntime(exec, "http://localhost")
	servers := mcp_servers.BuildModuleServers(runtime)

	srv, ok := servers[*module]
	if !ok {
		names := make([]string, 0, len(servers))
		for n := range servers {
			names = append(names, n)
		}
		sort.Strings(names)
		fmt.Fprintf(os.Stderr, "未知模块 %q，可用模块: %v\n", *module, names)
		os.Exit(1)
	}

	// stdio 模式下不能向 stdout 打印日志，只能写 stderr
	fmt.Fprintf(os.Stderr, "[mcpd] 以标准 MCP(stdio) 提供模块 %q，工具数=%d，mock=%v\n", *module, len(srv.ListTools()), *mock)
	if err := srv.ServeStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[mcpd] serve 失败: %v\n", err)
		os.Exit(1)
	}
}
