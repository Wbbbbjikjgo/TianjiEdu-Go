package main

import (
	"flag"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"

	"tjxt/pkg/nacos"
)

type GatewayConfig struct {
	Name     string
	Host     string
	Port     int
	Nacos    nacos.NacosConfig
	Services map[string]string // serviceName -> routePrefix
	Log      struct {
		Mode  string
		Level string
	}
}

// dynamicProxyManager 动态代理管理器
type dynamicProxyManager struct {
	discovery *nacos.ServiceDiscovery
	proxies   sync.Map // serviceName -> *httputil.ReverseProxy (cached)
}

func main() {
	var configFile string
	flag.StringVar(&configFile, "f", "app/gateway/etc/gateway.yaml", "config file")
	flag.Parse()

	var c GatewayConfig
	conf.MustLoad(configFile, &c)

	// 1. 创建 Nacos NamingClient
	namingClient, err := nacos.NewNamingClient(c.Nacos)
	if err != nil {
		logx.Errorf("创建 Nacos 客户端失败: %v", err)
		panic(fmt.Sprintf("创建 Nacos 客户端失败: %v", err))
	}

	// 2. 创建服务发现管理器
	discovery := nacos.NewServiceDiscovery(namingClient, c.Nacos.Group)

	// 3. 订阅所有服务
	serviceNames := make([]string, 0, len(c.Services))
	for name := range c.Services {
		serviceNames = append(serviceNames, name)
	}
	if err := discovery.Subscribe(serviceNames); err != nil {
		logx.Errorf("订阅 Nacos 服务失败: %v", err)
		panic(fmt.Sprintf("订阅 Nacos 服务失败: %v", err))
	}

	// 4. 构建动态代理管理器
	dpm := &dynamicProxyManager{discovery: discovery}

	// 5. 构建路由前缀 -> 服务名映射
	prefixToService := make(map[string]string)
	for svcName, prefix := range c.Services {
		prefixToService[prefix] = svcName
	}

	mux := http.NewServeMux()

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// 处理所有代理请求
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handleDynamicProxy(w, r, prefixToService, dpm)
	})

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	fmt.Printf("网关启动在端口 %d (Nacos 动态路由)\n", c.Port)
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

func handleDynamicProxy(
	w http.ResponseWriter, r *http.Request,
	prefixToService map[string]string,
	dpm *dynamicProxyManager,
) {
	path := r.URL.Path

	for prefix, serviceName := range prefixToService {
		if strings.HasPrefix(path, prefix+"/") || path == prefix {
			// 从 Nacos 获取一个健康实例
			instance, err := dpm.discovery.GetOneInstance(serviceName)
			if err != nil || instance == nil {
				logx.Errorf("服务 %s 无可用实例: %v", serviceName, err)
				http.Error(w, "service unavailable", http.StatusServiceUnavailable)
				return
			}

			target := fmt.Sprintf("http://%s:%d", instance.Ip, instance.Port)
			targetURL, _ := url.Parse(target)

			// 获取或创建代理
			proxy, _ := dpm.proxies.LoadOrStore(serviceName, httputil.NewSingleHostReverseProxy(targetURL))
			p := proxy.(*httputil.ReverseProxy)

			// 去掉前缀，例如 /auth/login -> /login
			r.URL.Path = strings.TrimPrefix(path, prefix)
			if r.URL.Path == "" {
				r.URL.Path = "/"
			}
			r.URL.Host = targetURL.Host
			r.Host = targetURL.Host

			fmt.Printf("转发: %s -> %s%s\n", path, target, r.URL.Path)
			p.ServeHTTP(w, r)
			return
		}
	}

	fmt.Printf("未匹配任何服务: %s\n", path)
	http.Error(w, "service not found", http.StatusNotFound)
}
