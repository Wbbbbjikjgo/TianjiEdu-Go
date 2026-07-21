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
)

type GatewayConfig struct {
	Name string
	Host string
	Port int
	Upstream map[string]struct {
		Target string
	}
	Log struct {
		Mode  string
		Level string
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
		fmt.Printf("已注册服务: %s -> %s\n", name, upstream.Target)
	}

	mux := http.NewServeMux()

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// 处理所有代理请求
	mux.HandleFunc("/", handleProxy)

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	fmt.Printf("网关启动在端口 %d\n", c.Port)
	if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil {
		logx.Errorf("网关启动失败: %v", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, requestId")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handleProxy(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	fmt.Printf("收到请求: %s %s\n", r.Method, path)

	// 检查是否匹配已知的服务前缀
	for prefix, serviceName := range routeMap {
		if strings.HasPrefix(path, prefix+"/") || path == prefix {
			fmt.Printf("匹配服务: %s -> %s\n", path, serviceName)
			proxy, ok := proxies[serviceName]
			if ok {
				// 去掉前缀，例如 /auth/login -> /login
				r.URL.Path = strings.TrimPrefix(path, prefix)
				if r.URL.Path == "" {
					r.URL.Path = "/"
				}
				fmt.Printf("转发到: %s\n", r.URL.Path)
				proxy.ServeHTTP(w, r)
				return
			}
			fmt.Printf("服务未找到代理: %s\n", serviceName)
		}
	}

	fmt.Printf("未匹配任何服务: %s\n", path)
	http.Error(w, "service not found", http.StatusNotFound)
}
