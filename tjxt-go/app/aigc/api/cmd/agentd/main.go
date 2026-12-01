package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"

	"tjxt/app/aigc/api/internal/config"
	"tjxt/app/aigc/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

var (
	configFile = flag.String("f", "app/aigc/api/etc/aigc.yaml", "the config file")
	agentName  = flag.String("agent", "", "agent to run: course/trade/user/learning/exam/promotion/remark/search/message/auth/knowledge/skill/chart")
	port       = flag.Int("port", 0, "agent listen port (default A2A.AgentBasePort)")
)

func main() {
	flag.Parse()
	if *agentName == "" {
		logx.Error("必须通过 -agent 指定要启动的 Agent")
		os.Exit(1)
	}
	var c config.Config
	conf.MustLoad(*configFile, &c)
	svc.NewServiceContextWithOptions(c, svc.Options{StandaloneAgent: *agentName, StandalonePort: *port})
	logx.Infof("独立 Agent [%s] 已就绪，按 Ctrl+C 退出", *agentName)

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
}
