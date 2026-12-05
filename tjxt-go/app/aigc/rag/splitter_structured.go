package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ===== JSON =====

// JSONSplitter 按顶层键/数组元素切分，保持结构完整；长数组按元素分组并附带键路径。
type JSONSplitter struct{}

func (JSONSplitter) Name() string { return "json" }

func (JSONSplitter) CanHandle(ext, mime string) bool {
	return ext == ".json" || strings.Contains(strings.ToLower(mime), "json")
}

func (JSONSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	dec := json.NewDecoder(bytes.NewReader(src.Data))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("解析 JSON 失败: %w", err)
	}
	chunks := jsonNodeChunks(root, nil, src.Name, opts)
	if len(chunks) == 0 {
		chunks = append(chunks, Chunk{Content: src.Text(), Source: src.Name, ContentType: "json"})
	}
	return chunks, nil
}

func jsonNodeChunks(node any, pathKey []string, name string, opts SplitOptions) []Chunk {
	// 使用紧凑 JSON：缩进会引入大量换行 token，导致“分组时能放下、递归时又超限”的死循环。
	raw, err := json.Marshal(node)
	if err != nil {
		return nil
	}
	pathStr := jsonPath(pathKey)
	prefix := ""
	if pathStr != "" {
		prefix = "键路径: " + pathStr + "\n"
	}
	rawContent := string(raw)
	content := prefix + rawContent

	// 判断“结构本身”是否超限（不把键路径前缀算进去，否则前缀会让同一数组反复下钻）。
	if opts.count(rawContent) <= opts.MaxTokens || isJSONLeaf(node) {
		titles := []string{}
		if pathStr != "" {
			titles = strings.Split(strings.TrimPrefix(pathStr, "$."), ".")
		}
		section := ""
		if len(titles) > 0 {
			section = titles[len(titles)-1]
		}
		return []Chunk{{
			Content: content, Source: name, Section: section, SectionPath: titles,
			ContentType: "json", Metadata: map[string]string{"keyPath": pathStr},
		}}
	}

	switch v := node.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var out []Chunk
		for _, k := range keys {
			out = append(out, jsonNodeChunks(v[k], append(pathKey, k), name, opts)...)
		}
		return out
	case []any:
		return jsonArrayChunks(v, pathKey, name, opts)
	default:
		return []Chunk{{Content: content, Source: name, ContentType: "json",
			Metadata: map[string]string{"keyPath": pathStr}}}
	}
}

func jsonArrayChunks(arr []any, pathKey []string, name string, opts SplitOptions) []Chunk {
	var out []Chunk
	start := 0
	for start < len(arr) {
		end := start + 1
		// 尝试把更多元素塞进一个组，直到超过 token 上限
		for end < len(arr) {
			candidate := append(append([]any(nil), arr[start:end]...), arr[end])
			raw, _ := json.Marshal(candidate)
			if opts.count(string(raw)) > opts.MaxTokens && end > start {
				break
			}
			end++
		}
		group := arr[start:end]
		if len(group) == 1 {
			// 单个元素仍超过上限：直接下钻该元素，避免对同一个数组无限递归。
			elemPath := append(append([]string(nil), pathKey...), fmt.Sprintf("[%d]", start))
			out = append(out, jsonNodeChunks(group[0], elemPath, name, opts)...)
		} else {
			grpPath := append(append([]string(nil), pathKey...), fmt.Sprintf("[%d:%d]", start, end))
			out = append(out, jsonNodeChunks(group, grpPath, name, opts)...)
		}
		start = end
	}
	return out
}

func isJSONLeaf(node any) bool {
	switch node.(type) {
	case map[string]any, []any:
		return false
	default:
		return true
	}
}

func jsonPath(pathKey []string) string {
	if len(pathKey) == 0 {
		return "$"
	}
	var sb strings.Builder
	sb.WriteString("$")
	for _, p := range pathKey {
		if strings.HasPrefix(p, "[") {
			sb.WriteString(p)
		} else {
			sb.WriteString(".")
			sb.WriteString(p)
		}
	}
	return sb.String()
}

// ===== YAML =====

// YAMLSplitter 按顶层键切分，保持结构完整；YAML 无标准库解析时使用缩进规则。
type YAMLSplitter struct{}

func (YAMLSplitter) Name() string { return "yaml" }

func (YAMLSplitter) CanHandle(ext, mime string) bool {
	return ext == ".yaml" || ext == ".yml" || strings.Contains(strings.ToLower(mime), "yaml")
}

var yamlTopKeyRe = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_.-]*)\s*:`)

func (YAMLSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	text := strings.ReplaceAll(src.Text(), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	var chunks []Chunk
	var key string
	var buf []string
	startLine := 1
	flush := func(endLine int) {
		body := strings.TrimRight(strings.Join(buf, "\n"), "\n")
		if strings.TrimSpace(body) == "" {
			buf = buf[:0]
			return
		}
		prefix := ""
		path := []string{}
		if key != "" {
			prefix = key + ":\n"
			path = []string{key}
		}
		chunks = append(chunks, Chunk{
			Content: prefix + body, Source: src.Name, Section: key, SectionPath: path,
			LineStart: startLine, LineEnd: endLine, ContentType: "yaml",
			Metadata: map[string]string{"keyPath": "$." + key},
		})
		buf = buf[:0]
	}

	for i, line := range lines {
		if m := yamlTopKeyRe.FindStringSubmatch(line); len(m) == 2 && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			flush(i)
			key = m[1]
			startLine = i + 1
			buf = append(buf, line)
			continue
		}
		if len(buf) == 0 && strings.TrimSpace(line) == "" {
			continue
		}
		buf = append(buf, line)
	}
	flush(len(lines))
	if len(chunks) == 0 {
		return TextSplitter{}.Split(context.Background(), src, opts)
	}
	return chunks, nil
}
