package rag

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"strings"
)

// ===== TXT / 纯文本 =====

// TextSplitter 纯文本：优先识别空行分段与编号/序号式标题，退化为按段落聚合。
type TextSplitter struct{}

func (TextSplitter) Name() string { return "text" }

func (TextSplitter) CanHandle(ext, mime string) bool {
	if ext == ".txt" || ext == ".log" || ext == ".text" {
		return true
	}
	m := strings.ToLower(mime)
	return strings.HasPrefix(m, "text/plain")
}

var textHeadingRe = regexp.MustCompile(`^(?:第[一二三四五六七八九十百零\d]+[章节部分篇]|[一二三四五六七八九十]+、|\d+(?:\.\d+)*[.、\s]|Chapter\s+\d+)`)

func (TextSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	text := strings.ReplaceAll(src.Text(), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	var chunks []Chunk
	var path []mdHeading
	var body []mdSegment

	flush := func() {
		if len(body) == 0 {
			return
		}
		titles := make([]string, 0, len(path))
		for _, h := range path {
			titles = append(titles, h.text)
		}
		section := ""
		if len(titles) > 0 {
			section = titles[len(titles)-1]
		}
		prefix := ""
		if len(titles) > 0 {
			prefix = strings.Join(titles, " > ") + "\n\n"
		}
		for _, s := range body {
			chunks = append(chunks, Chunk{
				Source: src.Name, Section: section, SectionPath: titles,
				LineStart: s.startLine, LineEnd: s.endLine, ContentType: s.kind,
				Content: prefix + s.text,
			})
		}
		body = body[:0]
	}

	i := 0
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			i++
			continue
		}
		if textHeadingRe.MatchString(trimmed) && len([]rune(trimmed)) <= 60 {
			flush()
			path = []mdHeading{{level: 1, text: trimmed}}
			i++
			continue
		}
		start := i
		var sb strings.Builder
		for i < len(lines) {
			if strings.TrimSpace(lines[i]) == "" {
				break
			}
			sb.WriteString(lines[i])
			sb.WriteString("\n")
			i++
		}
		body = append(body, mdSegment{kind: "paragraph", text: strings.TrimRight(sb.String(), "\n"),
			startLine: start + 1, endLine: i})
	}
	flush()
	return chunks, nil
}

// ===== HTML =====

// HTMLSplitter 按语义标签切分：h1-h6/section/article/p/li/table/pre；
// 先剥离 script/style/nav/footer 等噪声，表格与代码块原子化。
type HTMLSplitter struct{}

func (HTMLSplitter) Name() string { return "html" }

func (HTMLSplitter) CanHandle(ext, mime string) bool {
	return ext == ".html" || ext == ".htm" || strings.Contains(strings.ToLower(mime), "text/html")
}

var (
	htmlNoiseRe = regexp.MustCompile(`(?is)<(?:script|style|nav|footer|noscript|iframe)[^>]*>.*?</(?:script|style|nav|footer|noscript|iframe)>`)
	htmlPreRe   = regexp.MustCompile(`(?is)<pre[^>]*>(.*?)</pre>`)
	htmlTableRe = regexp.MustCompile(`(?is)<table[^>]*>(.*?)</table>`)
	htmlRowRe   = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	htmlCellRe  = regexp.MustCompile(`(?is)<t[dh][^>]*>(.*?)</t[dh]>`)
	htmlHRe     = regexp.MustCompile(`(?is)<h([1-6])[^>]*>(.*?)</h[1-6]>`)
	htmlLIRe    = regexp.MustCompile(`(?is)<li[^>]*>(.*?)</li>`)
	htmlBlockRe = regexp.MustCompile(`(?is)</?(p|div|section|article|blockquote|br|ul|ol|dl|dt|dd|h[1-6])[^>]*>`)
	htmlTagRe   = regexp.MustCompile(`(?s)<[^>]+>`)
)

func (HTMLSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	raw := htmlNoiseRe.ReplaceAllString(src.Text(), " ")

	// 先抽出代码块与表格，转成 Markdown 结构（代码围栏 / 表格行），避免后续被当普通标签清掉。
	var preserves []string
	placeholder := func(s string) string {
		preserves = append(preserves, s)
		return fmt.Sprintf("\n__HTML_BLOCK_%d__\n", len(preserves)-1)
	}
	raw = htmlPreRe.ReplaceAllStringFunc(raw, func(m string) string {
		sub := htmlPreRe.FindStringSubmatch(m)
		code := html.UnescapeString(htmlTagRe.ReplaceAllString(sub[1], ""))
		return placeholder("```\n" + strings.TrimRight(code, "\n") + "\n```")
	})
	raw = htmlTableRe.ReplaceAllStringFunc(raw, func(m string) string {
		sub := htmlTableRe.FindStringSubmatch(m)
		var rows []string
		for _, rm := range htmlRowRe.FindAllStringSubmatch(sub[1], -1) {
			var cells []string
			for _, cm := range htmlCellRe.FindAllStringSubmatch(rm[1], -1) {
				text := html.UnescapeString(strings.TrimSpace(htmlTagRe.ReplaceAllString(cm[1], "")))
				cells = append(cells, text)
			}
			if len(cells) > 0 {
				rows = append(rows, "| "+strings.Join(cells, " | ")+" |")
			}
		}
		return placeholder(strings.Join(rows, "\n"))
	})

	// 标题 -> Markdown 标题
	raw = htmlHRe.ReplaceAllStringFunc(raw, func(m string) string {
		sub := htmlHRe.FindStringSubmatch(m)
		level := sub[1]
		text := html.UnescapeString(strings.TrimSpace(htmlTagRe.ReplaceAllString(sub[2], "")))
		return "\n" + strings.Repeat("#", len(level)) + " " + text + "\n"
	})
	// 列表项 -> Markdown 列表
	raw = htmlLIRe.ReplaceAllStringFunc(raw, func(m string) string {
		sub := htmlLIRe.FindStringSubmatch(m)
		text := html.UnescapeString(strings.TrimSpace(htmlTagRe.ReplaceAllString(sub[1], "")))
		return "\n- " + text + "\n"
	})
	raw = htmlBlockRe.ReplaceAllString(raw, "\n")
	raw = htmlTagRe.ReplaceAllString(raw, "")
	raw = html.UnescapeString(raw)

	// 还原代码/表格块
	for i, b := range preserves {
		raw = strings.ReplaceAll(raw, fmt.Sprintf("__HTML_BLOCK_%d__", i), b)
	}
	raw = collapseBlankLines(raw)

	chunks := splitMarkdown(raw, src.Name, opts)
	return chunks, nil
}

func collapseBlankLines(s string) string {
	s = regexp.MustCompile(`\n{3,}`).ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}
