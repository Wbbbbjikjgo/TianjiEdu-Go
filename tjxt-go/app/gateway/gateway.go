package main

import (
	"crypto/rsa"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"tjxt/pkg/jwtauth"
	"tjxt/pkg/nacos"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

type GatewayConfig struct {
	Name     string
	Host     string
	Port     int
	Nacos    nacos.NacosConfig
	Services map[string]string // serviceName -> routePrefix
	Auth     struct {
		AuthService  string   `json:",default=auth-api"`
		ExcludePaths []string `json:",optional"`
	}
	Log struct {
		Mode  string
		Level string
	}
}

// dynamicProxyManager 动态代理管理器
type dynamicProxyManager struct {
	discovery *nacos.ServiceDiscovery
	proxies   sync.Map // serviceName -> *httputil.ReverseProxy (cached)
}

// authManager 网关鉴权：校验 RS256 token 并注入 user-info/token-info
type authManager struct {
	discovery   *nacos.ServiceDiscovery
	authService string
	exclude     []string
	mu          sync.RWMutex
	pub         *rsa.PublicKey
}

func newAuthManager(discovery *nacos.ServiceDiscovery, authService string, exclude []string) *authManager {
	if authService == "" {
		authService = "auth-api"
	}
	return &authManager{discovery: discovery, authService: authService, exclude: exclude}
}

// loadJwksLoop 从 auth 服务拉取公钥（对应 Java JwtSignerHolder）
func (a *authManager) loadJwksLoop() {
	for {
		instance, err := a.discovery.GetOneInstance(a.authService)
		if err == nil && instance != nil {
			jwkURL := fmt.Sprintf("http://%s:%d/jwks", instance.Ip, instance.Port)
			resp, err := http.Get(jwkURL)
			if err == nil {
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				pub, err := jwtauth.ParsePublicKeyBase64(string(body))
				if err == nil {
					a.mu.Lock()
					a.pub = pub
					a.mu.Unlock()
					logx.Infof("网关加载 JWT 公钥成功: %s", jwkURL)
					return
				}
			}
		}
		time.Sleep(5 * time.Second)
	}
}

func (a *authManager) verify(token string) (*jwtauth.LoginUser, error) {
	a.mu.RLock()
	pub := a.pub
	a.mu.RUnlock()
	if pub == nil {
		return nil, fmt.Errorf("jwt公钥尚未加载")
	}
	return jwtauth.ParseToken(pub, token)
}

func (a *authManager) isExcluded(method, path string) bool {
	for _, pat := range a.exclude {
		m := ""
		pp := pat
		if idx := strings.Index(pat, ":"); idx > 0 {
			prefix := pat[:idx]
			if isHTTPMethod(prefix) {
				m = prefix
				pp = pat[idx+1:]
			}
		}
		if m != "" && !strings.EqualFold(m, method) {
			continue
		}
		if matchPath(pp, path) {
			return true
		}
	}
	return false
}

func isHTTPMethod(s string) bool {
	switch strings.ToUpper(s) {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions:
		return true
	default:
		return false
	}
}

func matchPath(pattern, path string) bool {
	if pattern == "" {
		return false
	}
	if pattern == path {
		return true
	}
	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return path == prefix || strings.HasPrefix(path, prefix+"/")
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := strings.TrimSuffix(pattern, "/*")
		if !strings.HasPrefix(path, prefix+"/") {
			return false
		}
		rest := path[len(prefix)+1:]
		return rest != "" && !strings.Contains(rest, "/")
	}
	return false
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"code":40101,"msg":"请先登录","data":null}`))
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

	// 5. 构建鉴权管理器并异步加载公钥（对应 Java JwtSignerHolder）
	am := newAuthManager(discovery, c.Auth.AuthService, c.Auth.ExcludePaths)
	go am.loadJwksLoop()

	// 6. 构建路由前缀 -> 服务名映射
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
		handleDynamicProxy(w, r, prefixToService, dpm, am)
	})

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	fmt.Printf("网关启动在端口 %d (Nacos 动态路由 + JWT 鉴权)\n", c.Port)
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
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, requestId, user-info, token-info")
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
	w http.ResponseWriter,
	r *http.Request,
	prefixToService map[string]string,
	dpm *dynamicProxyManager,
	am *authManager,
) {
	path := r.URL.Path

	// ===== JWT 鉴权：非放行路径必须携带有效 token，成功后注入 user-info/token-info =====
	if am != nil && !am.isExcluded(r.Method, path) {
		token := r.Header.Get(jwtauth.AuthHeader)
		if token == "" {
			token = r.Header.Get("Authorization")
		}
		token = strings.TrimPrefix(token, "Bearer ")
		user, err := am.verify(token)
		if err != nil {
			logx.Errorf("网关鉴权失败: %s %s, %v", r.Method, path, err)
			writeUnauthorized(w)
			return
		}
		r.Header.Set(jwtauth.UserHeader, strconv.FormatInt(user.UserId, 10))
		r.Header.Set(jwtauth.TokenHeader, token)
	}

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
