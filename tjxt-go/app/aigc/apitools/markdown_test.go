package apitools

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestMarkdownTool(t *testing.T) {
	dir := t.TempDir()
	tl := MarkdownTool(dir)
	res, err := tl.InvokableRun(context.Background(), `{"title":"学习报告","content":"# 内容\nGo 课程","filename":"report"}`)
	if err != nil {
		t.Fatalf("markdown: %v", err)
	}
	if !strings.Contains(res, "report.md") {
		t.Fatalf("unexpected result: %s", res)
	}
	raw, err := os.ReadFile(dir + string(os.PathSeparator) + "report.md")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !strings.Contains(string(raw), "Go 课程") {
		t.Fatalf("unexpected file: %s", raw)
	}
}
