package apitools

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func TestSkillSandboxFileCRUDAndScript(t *testing.T) {
	dir := t.TempDir()
	tools := SkillSandboxTools(dir)
	if len(tools) != 6 {
		t.Fatalf("expected 6 sandbox tools, got %d", len(tools))
	}
	byName := map[string]*FuncTool{}
	for _, tl := range tools {
		ft := tl.(*FuncTool)
		byName[ft.Name] = ft
	}

	// 写文件
	write := byName["skill_write_file"]
	if _, err := write.Run(context.Background(), map[string]any{"path": "scripts/demo.txt", "content": "hello"}); err != nil {
		t.Fatalf("write: %v", err)
	}
	// 追加
	if _, err := write.Run(context.Background(), map[string]any{"path": "scripts/demo.txt", "content": " world", "append": true}); err != nil {
		t.Fatalf("append: %v", err)
	}
	// 读文件
	read := byName["skill_read_file"]
	res, err := read.Run(context.Background(), map[string]any{"path": "scripts/demo.txt"})
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := res.(map[string]any)["content"]; got != "hello world" {
		t.Fatalf("content = %v", got)
	}
	// 列目录
	list := byName["skill_list_files"]
	res, err = list.Run(context.Background(), map[string]any{"path": "scripts"})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if res.(map[string]any)["total"].(int) != 1 {
		t.Fatalf("expected 1 file, got %v", res)
	}
	// 路径逃逸必须被拒绝
	if _, err := read.Run(context.Background(), map[string]any{"path": "../outside.txt"}); err == nil {
		t.Fatal("expected path escape rejection")
	}

	// 脚本执行
	run := byName["run_skill_script"]
	scriptPath := "scripts/hello.sh"
	scriptBody := "#!/usr/bin/env bash\necho hello-script\n"
	if runtime.GOOS == "windows" {
		scriptPath = "scripts/hello.bat"
		scriptBody = "@echo off\necho hello-script\n"
	}
	if _, err := write.Run(context.Background(), map[string]any{"path": scriptPath, "content": scriptBody}); err != nil {
		t.Fatalf("write script: %v", err)
	}
	res, err = run.Run(context.Background(), map[string]any{"path": scriptPath})
	if err != nil {
		t.Fatalf("run script: %v", err)
	}
	raw, _ := json.Marshal(res)
	if !strings.Contains(string(raw), "hello-script") {
		t.Fatalf("script output not captured: %s", raw)
	}
}
