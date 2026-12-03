package apitools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
)

// MarkdownTool 把内容整理成 Markdown 文件并保存到本地，作为「工具」给 Agent 使用
// （画图、写文件这类能力属于工具，而不是独立的 Agent）。
func MarkdownTool(dir string) *FuncTool {
	return &FuncTool{
		Name: "create_markdown",
		Desc: "把整理好的内容保存成本地 Markdown 文件，返回文件路径。用于生成报告/笔记/文档。",
		Params: map[string]*schema.ParameterInfo{
			"title":    {Type: schema.String, Desc: "文档标题"},
			"content":  {Type: schema.String, Desc: "Markdown 正文内容", Required: true},
			"filename": {Type: schema.String, Desc: "文件名（可选，默认按标题+时间生成）"},
		},
		Run: func(ctx context.Context, args map[string]any) (any, error) {
			content := str(args["content"])
			if strings.TrimSpace(content) == "" {
				return nil, fmt.Errorf("content 不能为空")
			}
			title := str(args["title"])
			if dir == "" {
				dir = "app/aigc/output"
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("创建目录失败: %w", err)
			}
			name := sanitizeFileName(str(args["filename"]))
			if name == "" {
				base := sanitizeFileName(title)
				if base == "" {
					base = "doc"
				}
				name = base + "-" + time.Now().Format("20060102-150405")
			}
			if !strings.HasSuffix(strings.ToLower(name), ".md") {
				name += ".md"
			}
			full := filepath.Join(dir, name)
			body := content
			if title != "" && !strings.HasPrefix(strings.TrimSpace(content), "#") {
				body = "# " + title + "\n\n" + content
			}
			if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
				return nil, fmt.Errorf("写入文件失败: %w", err)
			}
			return map[string]any{
				"path": full, "title": title, "bytes": len(body),
			}, nil
		},
	}
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	name = nonAlnum.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-_")
	if len(name) > 60 {
		name = name[:60]
	}
	return name
}
