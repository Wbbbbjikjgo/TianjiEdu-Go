package apitools

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

// 通过解析各后端模块真实的路由注册代码，校验「所有 API 路由都已被封装成工具」。
func TestCatalogCoversEveryBackendRoute(t *testing.T) {
	// 模块 -> 路由注册源文件（相对 apitools 包目录）
	files := map[string]string{
		"course":    "../../course/api/course.go",
		"trade":     "../../trade/api/trade.go",
		"user":      "../../user/api/user.go",
		"learning":  "../../learning/api/learning.go",
		"exam":      "../../exam/api/exam.go",
		"promotion": "../../promotion/api/promotion.go",
		"remark":    "../../remark/api/remark.go",
		"search":    "../../search/api/search.go",
		"message":   "../../message/api/message.go",
		"auth":      "../../auth/api/auth.go",
		"pay":       "../../pay/api/pay.go",
		"data":      "../../data/api/data.go",
		"media":     "../../media/api/media.go",
	}

	have := map[string]bool{}
	for _, rt := range Catalog() {
		have[rt.Method+" "+rt.Path] = true
	}

	// 匹配 { Method: http.MethodX, Path: "/xxx", ... }（允许跨行与其它字段）
	methodPath := regexp.MustCompile(`(?s)Method:\s*http\.Method(\w+).*?Path:\s*"([^"]+)"`)
	httpMethod := map[string]string{
		"Get": http.MethodGet, "Post": http.MethodPost, "Put": http.MethodPut,
		"Delete": http.MethodDelete, "Patch": http.MethodPatch,
	}

	var missing []string
	for module, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("读取 %s 路由文件失败: %v", module, err)
		}
		for _, m := range methodPath.FindAllStringSubmatch(string(raw), -1) {
			method := httpMethod[m[1]]
			path := m[2]
			// 健康检查与支付回调不对外暴露为 Agent 工具
			if path == "/health" || strings.HasPrefix(path, "/notify/") {
				continue
			}
			if !have[method+" "+path] {
				missing = append(missing, module+"  "+method+" "+path)
			}
		}
	}
	if len(missing) > 0 {
		t.Fatalf("以下后端 API 路由尚未封装成工具:\n  %s", strings.Join(missing, "\n  "))
	}
}
