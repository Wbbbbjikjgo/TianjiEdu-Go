package apitools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tjxt/common/core/ctxdata"
)

type identityKey struct{}
type confirmedKey struct{}

// WithConfirmed 标记本次执行已获得用户对敏感操作的确认。
func WithConfirmed(ctx context.Context, ok bool) context.Context {
	return context.WithValue(ctx, confirmedKey{}, ok)
}

// ConfirmedFrom 读取敏感操作确认标记。
func ConfirmedFrom(ctx context.Context) bool {
	v, _ := ctx.Value(confirmedKey{}).(bool)
	return v
}

// Identity 调用后端接口时透传的身份信息。
type Identity struct {
	UserID int64
	Token  string
}

// WithIdentity 把登录身份注入上下文。
func WithIdentity(ctx context.Context, userID int64, token string) context.Context {
	return context.WithValue(ctx, identityKey{}, Identity{UserID: userID, Token: token})
}

// IdentityFrom 从上下文读取身份；优先显式注入，其次从 ctxdata 读取。
func IdentityFrom(ctx context.Context) Identity {
	if id, ok := ctx.Value(identityKey{}).(Identity); ok {
		if id.UserID == 0 {
			id.UserID = ctxdata.GetUserId(ctx)
		}
		return id
	}
	id := Identity{UserID: ctxdata.GetUserId(ctx)}
	if t, ok := ctx.Value("token").(string); ok {
		id.Token = t
	}
	return id
}

// Executor 调用后端 HTTP API；Mock 模式下返回模拟数据（无需后端/API key 即可跑通链路）。
type Executor struct {
	Gateway string
	Mock    bool
	Timeout time.Duration
}

func NewExecutor(gateway string, mock bool) *Executor {
	return &Executor{Gateway: strings.TrimRight(gateway, "/"), Mock: mock, Timeout: 20 * time.Second}
}

// Execute 执行一个路由。
func (e *Executor) Execute(ctx context.Context, route Route, args map[string]any) (string, error) {
	if e.Mock || e.Gateway == "" {
		return mockResult(route, args), nil
	}

	path, query, body, err := buildRequest(route, args)
	if err != nil {
		return "", err
	}
	full := e.Gateway + ModulePrefix[route.Module] + path
	if len(query) > 0 {
		full += "?" + query.Encode()
	}

	var reader io.Reader
	if route.Method == http.MethodPost || route.Method == http.MethodPut || route.Method == http.MethodPatch {
		if route.RawBodyParam != "" {
			v, ok := args[route.RawBodyParam]
			if !ok || v == nil {
				return "", fmt.Errorf("缺少请求体参数 %s", route.RawBodyParam)
			}
			raw, err := json.Marshal(v)
			if err != nil {
				return "", fmt.Errorf("请求体序列化失败: %w", err)
			}
			reader = bytes.NewReader(raw)
		} else if body != nil {
			raw, _ := json.Marshal(body)
			reader = bytes.NewReader(raw)
		}
	}
	req, err := http.NewRequestWithContext(ctx, route.Method, full, reader)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	id := IdentityFrom(ctx)
	if id.UserID > 0 {
		req.Header.Set("user-info", strconv.FormatInt(id.UserID, 10))
	}
	if id.Token != "" {
		req.Header.Set("token-info", id.Token)
	}
	if e.Timeout <= 0 {
		e.Timeout = 20 * time.Second
	}
	client := &http.Client{Timeout: e.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用 %s 失败: %w", route.Path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	// 统一响应封装 {code,msg,data}
	var env struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err == nil && (env.Code != 0 || env.Msg != "") {
		if env.Code != 0 && env.Code != 200 {
			return "", fmt.Errorf("%s", env.Msg)
		}
		if len(env.Data) > 0 && string(env.Data) != "null" {
			return string(env.Data), nil
		}
	}
	return strings.TrimSpace(string(raw)), nil
}

// buildRequest 把参数拆成 path/query/body。
func buildRequest(route Route, args map[string]any) (path string, query url.Values, body map[string]any, err error) {
	query = url.Values{}
	body = map[string]any{}
	used := map[string]bool{}

	path = route.Path
	for _, p := range route.Params {
		if p.In != "path" {
			continue
		}
		v, ok := args[p.Name]
		if !ok || v == nil || fmt.Sprintf("%v", v) == "" {
			return "", nil, nil, fmt.Errorf("缺少路径参数 %s", p.Name)
		}
		path = strings.ReplaceAll(path, ":"+p.Name, url.PathEscape(fmt.Sprintf("%v", v)))
		used[p.Name] = true
	}

	for _, p := range route.Params {
		if p.In == "path" || used[p.Name] {
			continue
		}
		if p.Name == route.RawBodyParam {
			// 顶层数组请求体在 Execute 中单独序列化
			used[p.Name] = true
			continue
		}
		v, ok := args[p.Name]
		if !ok || v == nil {
			continue
		}
		used[p.Name] = true
		if p.In == "query" || route.Method == http.MethodGet {
			query.Set(p.Name, joinArray(v))
		} else {
			body[p.Name] = v
		}
	}

	// 未在 schema 中声明的剩余参数：GET 放 query，其余放 body（给模型留出灵活性）
	for k, v := range args {
		if used[k] || k == "confirm" || k == route.RawBodyParam || v == nil {
			continue
		}
		if route.Method == http.MethodGet {
			query.Set(k, joinArray(v))
		} else {
			body[k] = v
		}
	}
	if len(body) == 0 {
		body = nil
	}
	return path, query, body, nil
}

func joinArray(v any) string {
	switch t := v.(type) {
	case []any:
		parts := make([]string, 0, len(t))
		for _, x := range t {
			parts = append(parts, fmt.Sprintf("%v", x))
		}
		return strings.Join(parts, ",")
	case []string:
		return strings.Join(t, ",")
	case []int64:
		parts := make([]string, 0, len(t))
		for _, x := range t {
			parts = append(parts, strconv.FormatInt(x, 10))
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprintf("%v", v)
	}
}

// mockResult 生成确定性的模拟数据，保证在无真实后端时可跑通整条链路。
func mockResult(route Route, args map[string]any) string {
	out := map[string]any{
		"mock":   true,
		"module": route.Module,
		"api":    route.Method + " " + route.Path,
		"params": args,
	}
	switch route.Module {
	case "course", "search":
		out["data"] = map[string]any{
			"total": 3,
			"list": []map[string]any{
				{"id": 1, "name": "Go 微服务实战", "price": 19900, "free": false, "score": 48, "sections": 12, "teacher": "张三", "coverUrl": "/cover/go.png"},
				{"id": 2, "name": "Java 并发编程", "price": 0, "free": true, "score": 46, "sections": 8, "teacher": "李四", "coverUrl": "/cover/java.png"},
				{"id": 3, "name": "Vue3 前端进阶", "price": 9900, "free": false, "score": 45, "sections": 10, "teacher": "王五", "coverUrl": "/cover/vue.png"},
			},
		}
	case "trade":
		out["data"] = map[string]any{
			"total": 2,
			"list": []map[string]any{
				{"id": 10001, "courseId": 1, "courseName": "Go 微服务实战", "totalAmount": 19900, "realAmount": 19900, "status": 2, "statusText": "已支付", "createTime": "2026-11-20 10:00:00"},
				{"id": 10002, "courseId": 2, "courseName": "Java 并发编程", "totalAmount": 0, "realAmount": 0, "status": 5, "statusText": "已报名", "createTime": "2026-11-18 09:30:00"},
			},
		}
	case "user":
		out["data"] = map[string]any{"id": 1, "username": "小天同学", "cellPhone": "13800000001", "type": 2, "status": 1}
	case "learning":
		out["data"] = map[string]any{
			"total": 1, "studyDays": 7, "totalHours": 12,
			"list": []map[string]any{
				{"courseId": 1, "courseName": "Go 微服务实战", "progress": 60, "lastSection": "第7章 服务治理"},
			},
		}
	case "promotion":
		out["data"] = map[string]any{
			"total": 2,
			"list": []map[string]any{
				{"id": 1, "name": "满100减20", "type": "满减券", "threshold": 10000, "discount": 2000, "status": "可用"},
				{"id": 2, "name": "新人9折", "type": "折扣券", "discount": 10, "status": "可用"},
			},
		}
	case "exam":
		out["data"] = map[string]any{
			"total": 2,
			"list": []map[string]any{
				{"id": 1, "name": "Go 基础选择题", "score": 5, "difficulty": 1, "type": "single"},
				{"id": 2, "name": "并发编程简答题", "score": 10, "difficulty": 3, "type": "short"},
			},
		}
	case "remark":
		out["data"] = map[string]any{"liked": true, "count": 12}
	case "message":
		out["data"] = map[string]any{"success": true, "messageId": "mock-msg-1001"}
	case "pay":
		out["data"] = map[string]any{"payOrderId": 90001, "status": "PAID", "payChannel": "alipay"}
	case "auth":
		out["data"] = map[string]any{"token": "mock-token", "expireAt": 1893456000}
	case "data":
		out["data"] = map[string]any{
			"todaySales": 128000, "todayOrders": 320, "newStudents": 88,
			"top10": []map[string]any{{"courseId": 1, "name": "Go 微服务实战", "sales": 56000}},
		}
	case "media":
		out["data"] = map[string]any{"fileId": "mock-file-1", "url": "/upload/mock.png", "signature": "mock-sign"}
	default:
		out["data"] = []any{}
	}
	raw, _ := json.Marshal(out)
	return string(raw)
}
