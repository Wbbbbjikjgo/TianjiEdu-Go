package rag

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestGenerateChunkSamples 生成人工校验用的切分可视化样例。
// 默认跳过；执行：
//
//	$env:WRITE_CHUNK_SAMPLES="1"; go test ./app/aigc/rag -run TestGenerateChunkSamples -v
func TestGenerateChunkSamples(t *testing.T) {
	if os.Getenv("WRITE_CHUNK_SAMPLES") != "1" {
		t.Skip("set WRITE_CHUNK_SAMPLES=1 to regenerate docs/rag文档切分样例.md")
	}

	md := "# 第1章 平台介绍\n\n天机学堂是一个在线教育平台。\n\n## 1.1 售后政策\n\n" +
		"支持 7 天无理由退款。\n\n```go\nfunc refund() bool {\n\treturn true\n}\n```\n\n" +
		"| 场景 | 规则 |\n|---|---|\n| 未学习 | 可退 |\n| 已学习 | 按比例退 |\n"
	txt := "第一章 平台介绍\n\n天机学堂是一个在线教育平台。\n\n1.1 售后政策\n\n支持 7 天无理由退款。\n"
	htmlDoc := `<html><body><h1>平台介绍</h1><p>天机学堂是一个在线教育平台。</p>
<table><tr><td>场景</td><td>规则</td></tr><tr><td>未学习</td><td>可退</td></tr></table></body></html>`
	code := "package demo\n\n// Refund 判断是否可退。\nfunc Refund() bool {\n\treturn true\n}\n\nfunc Pay() bool {\n\treturn false\n}\n"
	csvData := "场景,规则\n未学习,可退\n已学习,按比例退\n"
	jsonData := `{"course":{"id":1,"name":"Go 微服务"},"tags":["Go","Java"],"list":[1,2,3,4,5]}`
	yamlData := "name: 天机学堂\nversion: 1.0\nserver:\n  port: 8094\n  host: localhost\n"
	pdfData := "%PDF-1.4 fake scan without text layer"

	samples := []struct {
		name string
		data []byte
		mime string
	}{
		{"sample.md", []byte(md), "text/markdown"},
		{"sample.txt", []byte(txt), "text/plain"},
		{"sample.html", []byte(htmlDoc), "text/html"},
		{"sample.go", []byte(code), "text/x-go"},
		{"sample.csv", []byte(csvData), "text/csv"},
		{"sample.json", []byte(jsonData), "application/json"},
		{"sample.yaml", []byte(yamlData), "application/yaml"},
		{"sample.docx", buildDocx(t), "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
		{"sample.xlsx", buildXLSX(t), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
		{"sample.pdf", []byte(pdfData), "application/pdf"},
	}

	var sb strings.Builder
	sb.WriteString("# RAG 文档切分可视化样例\n\n")
	sb.WriteString("> 由 `app/aigc/rag` 的自适应切分生成，MaxTokens=60，用于人工校验切分质量。\n\n")
	for _, s := range samples {
		c := NewChunker(60)
		chunks, err := c.ChunkData(s.name, s.data, s.mime)
		if err != nil {
			t.Logf("%s: %v", s.name, err)
			continue
		}
		fmt.Fprintf(&sb, "## %s（%d 块）\n\n", s.name, len(chunks))
		for _, ch := range chunks {
			fmt.Fprintf(&sb, "- **#%d** type=`%s` tokens=%d atomic=%v path=`%s` line=%d-%d page=%d-%d parent=`%s`\n",
				ch.Seq, ch.ContentType, ch.TokenCount, ch.Atomic,
				strings.Join(ch.SectionPath, " > "), ch.LineStart, ch.LineEnd, ch.PageStart, ch.PageEnd, ch.ParentID)
			if len(ch.Metadata) > 0 {
				fmt.Fprintf(&sb, "  - metadata: `%v`\n", ch.Metadata)
			}
			content := ch.Content
			if len([]rune(content)) > 400 {
				content = string([]rune(content)[:400]) + "…"
			}
			fmt.Fprintf(&sb, "  ~~~text\n%s\n  ~~~\n", indentBlock(content))
		}
		sb.WriteString("\n")
	}

	if err := os.WriteFile("../../../docs/rag文档切分样例.md", []byte(sb.String()), 0o644); err != nil {
		t.Fatalf("write sample doc: %v", err)
	}
	t.Logf("generated docs/rag文档切分样例.md (%d bytes)", len(sb.String()))
}

func indentBlock(s string) string {
	return strings.ReplaceAll(s, "\n", "\n  ")
}
