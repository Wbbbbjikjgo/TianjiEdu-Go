package main

import (
	"flag"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

type GatewayConfig struct {
	rest.RestConf
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}
	Upstream map[string]struct {
		Target string
	}
}

// 路由前缀 -> 服务名映射
var routeMap = map[string]string{
	"/user":      "UserService",
	"/course":    "CourseService",
	"/aigc":      "AigcService",
	"/search":    "SearchService",
	"/message":   "MessageService",
	"/trade":     "TradeService",
	"/learning":  "LearningService",
	"/remark":    "RemarkService",
	"/media":     "MediaService",
	"/exam":      "ExamService",
	"/pay":       "PayService",
	"/promotion": "PromotionService",
	"/auth":      "AuthService",
	"/data":      "DataService",
}

var proxies = make(map[string]*httputil.ReverseProxy)

func main() {
	var configFile string
	flag.StringVar(&configFile, "f", "app/gateway/etc/gateway.yaml", "config file")
	flag.Parse()

	var c GatewayConfig
	conf.MustLoad(configFile, &c)

	// 初始化反向代理
	for name, upstream := range c.Upstream {
		target, err := url.Parse("http://" + upstream.Target)
		if err != nil {
			logx.Errorf("解析上游地址失败: %s, err: %v", upstream.Target, err)
			continue
		}
		proxies[name] = httputil.NewSingleHostReverseProxy(target)
	}

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// 注册路由转发
	server.AddRoutes([]rest.Route{
		{
			Method:  http.MethodGet,
			Path:    "/health",
			Handler: func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("OK")) },
		},
	})

	// 注册所有前缀路由
	addProxyRoutes(server)

	fmt.Printf("网关启动在端口 %d\n", c.Port)
	server.Start()
}

func addProxyRoutes(server *rest.Server) {
	methods := []string{
		http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete,
		http.MethodPatch, http.MethodOptions, http.MethodHead,
	}
	for prefix := range routeMap {
		p := prefix
		for _, method := range methods {
			m := method
			server.AddRoute(rest.Route{
				Method: m,
				Path:   p + "/:path",
				Handler: func(w http.ResponseWriter, r *http.Request) {
					proxyRequest(w, r)
				},
			})
		}
	}
}

func proxyRequest(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := strings.SplitN(path, "/", 3)
	if len(parts) < 2 {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	prefix := "/" + parts[1]
	serviceName, ok := routeMap[prefix]
	if !ok {
		http.Error(w, "service not found", http.StatusNotFound)
		return
	}
	proxy, ok := proxies[serviceName]
	if !ok {
		http.Error(w, "proxy not configured", http.StatusBadGateway)
		return
	}
	proxy.ServeHTTP(w, r)
}
