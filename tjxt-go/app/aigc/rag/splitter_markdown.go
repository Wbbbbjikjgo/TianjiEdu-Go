package rag

import (
	"context"
	"regexp"
	"strings"
)

// MarkdownSplitter 按标题层级构建树后自顶向下切分：
//   - 每个 chunk 不跨章节，并自动继承完整标题路径作为前缀；
//   - 代码块(```)与表格(| ... |)视为原子单元不可拆分；
//   - 超长章节再按段落/句子二次切分（由 NormalizeChunks 统一递归降级并保留标题前缀）。
type MarkdownSplitter struct{}

func (MarkdownSplitter) Name() string { return "markdown" }

func (MarkdownSplitter) CanHandle(ext, mime string) bool {
	return ext == ".md" || ext == ".markdown" || strings.Contains(strings.ToLower(mime), "markdown")
}

func (MarkdownSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	return splitMarkdown(src.Text(), src.Name, opts), nil
}

type mdHeading struct {
	level int
	text  string
}

type mdSegment struct {
	kind      string // paragraph/code/table/list
	text      string
	startLine int
	endLine   int
	atomic    bool
}

var (
	mdHeadingRe = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*#*\s*$`)
	mdQRe       = regexp.MustCompile(`^Q\d+[:：].+`)
	mdListRe    = regexp.MustCompile(`^\s*(?:[-*+]\s+|\d+[.)、]\s+)`)
)

func splitMarkdown(text, name string, opts SplitOptions) []Chunk {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	var (
		stack   []mdHeading
		body    []mdSegment
		chunks  []Chunk
	)

	flush := func() {
		if len(body) == 0 {
			return
		}
		path := append([]mdHeading(nil), stack...)
		chunks = append(chunks, buildMarkdownSection(path, body, name, opts)...)
		body = body[:0]
	}

	i := 0
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		// 标题
		if m := mdHeadingRe.FindStringSubmatch(trimmed); len(m) == 3 {
			flush()
			level := len(m[1])
			title := strings.TrimSpace(m[2])
			for len(stack) > 0 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, mdHeading{level: level, text: title})
			i++
			continue
		}

		// 空行：段落分隔
		if trimmed == "" {
			i++
			continue
		}

		// 代码块 ``` / ~~~
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence := trimmed[:3]
			start := i
			i++
			var sb strings.Builder
			sb.WriteString(line)
			sb.WriteString("\n")
			for i < len(lines) {
				sb.WriteString(lines[i])
				if strings.HasPrefix(strings.TrimSpace(lines[i]), fence) {
					i++
					break
				}
				sb.WriteString("\n")
				i++
			}
			body = append(body, mdSegment{kind: "code", text: strings.TrimRight(sb.String(), "\n"),
				startLine: start + 1, endLine: i, atomic: true})
			continue
		}

		// 表格：连续的 | ... | 行（含分隔行），整体原子
		if strings.HasPrefix(trimmed, "|") {
			start := i
			var sb strings.Builder
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				sb.WriteString(strings.TrimRight(lines[i], " \t"))
				sb.WriteString("\n")
				i++
			}
			body = append(body, mdSegment{kind: "table", text: strings.TrimRight(sb.String(), "\n"),
				startLine: start + 1, endLine: i, atomic: true})
			continue
		}

		// 列表：连续列表项作为一个段落（切分时按段落处理，不截断单条）
		if mdListRe.MatchString(line) {
			start := i
			var sb strings.Builder
			for i < len(lines) {
				l := lines[i]
				if strings.TrimSpace(l) == "" {
					break
				}
				if mdHeadingRe.MatchString(strings.TrimSpace(l)) || strings.HasPrefix(strings.TrimSpace(l), "```") ||
					strings.HasPrefix(strings.TrimSpace(l), "|") {
					break
				}
				sb.WriteString(l)
				sb.WriteString("\n")
				i++
			}
			body = append(body, mdSegment{kind: "list", text: strings.TrimRight(sb.String(), "\n"),
				startLine: start + 1, endLine: i})
			continue
		}

		// 普通段落：连续非空行
		start := i
		var sb strings.Builder
		for i < len(lines) {
			l := lines[i]
			t := strings.TrimSpace(l)
			if t == "" || mdHeadingRe.MatchString(t) || strings.HasPrefix(t, "```") ||
				strings.HasPrefix(t, "~~~") || strings.HasPrefix(t, "|") || mdListRe.MatchString(l) {
				break
			}
			sb.WriteString(l)
			sb.WriteString("\n")
			i++
		}
		if sb.Len() > 0 {
			body = append(body, mdSegment{kind: "paragraph", text: strings.TrimRight(sb.String(), "\n"),
				startLine: start + 1, endLine: i})
		}
	}
	flush()
	return chunks
}

func buildMarkdownSection(path []mdHeading, segs []mdSegment, name string, opts SplitOptions) []Chunk {
	prefix := headingPrefix(path)
	titles := make([]string, 0, len(path))
	for _, h := range path {
		titles = append(titles, h.text)
	}
	section := ""
	question := ""
	if len(titles) > 0 {
		section = titles[len(titles)-1]
		if mdQRe.MatchString(section) {
			question = section
		}
	}

	hasAtomic := false
	for _, s := range segs {
		if s.atomic {
			hasAtomic = true
			break
		}
	}

	// 全是普通段落且总长不超限 → 合并为一个块
	if !hasAtomic {
		var all strings.Builder
		if prefix != "" {
			all.WriteString(prefix)
			all.WriteString("\n\n")
		}
		for i, s := range segs {
			if i > 0 {
				all.WriteString("\n\n")
			}
			all.WriteString(s.text)
		}
		if opts.count(all.String()) <= opts.MaxTokens {
			return []Chunk{{
				Content: all.String(), Source: name, Question: question, Section: section,
				SectionPath: titles, LineStart: segs[0].startLine, LineEnd: segs[len(segs)-1].endLine,
				ContentType: dominantKind(segs),
			}}
		}
	}

	// 代码/表格保持原子独立成块；普通段落按长度合并，超长交给 NormalizeChunks 降级。
	out := make([]Chunk, 0, len(segs))
	var buf []mdSegment
	flushBuf := func() {
		if len(buf) == 0 {
			return
		}
		var text strings.Builder
		if prefix != "" {
			text.WriteString(prefix)
			text.WriteString("\n\n")
		}
		for i, s := range buf {
			if i > 0 {
				text.WriteString("\n\n")
			}
			text.WriteString(s.text)
		}
		out = append(out, Chunk{
			Content: text.String(), Source: name, Question: question, Section: section, SectionPath: titles,
			LineStart: buf[0].startLine, LineEnd: buf[len(buf)-1].endLine, ContentType: dominantKind(buf),
		})
		buf = nil
	}
	withPrefix := func(s mdSegment) string {
		if prefix == "" {
			return s.text
		}
		return prefix + "\n\n" + s.text
	}

	for _, s := range segs {
		if s.atomic {
			flushBuf()
			out = append(out, Chunk{
				Content: withPrefix(s), Source: name, Question: question, Section: section, SectionPath: titles,
				LineStart: s.startLine, LineEnd: s.endLine, ContentType: s.kind, Atomic: true,
			})
			continue
		}
		if len(buf) > 0 {
			var candidate strings.Builder
			candidate.WriteString(withPrefix(s))
			for _, b := range buf {
				candidate.WriteString("\n\n")
				candidate.WriteString(b.text)
			}
			if opts.count(candidate.String()) > opts.MaxTokens {
				flushBuf()
			}
		}
		buf = append(buf, s)
	}
	flushBuf()
	return out
}

func headingPrefix(path []mdHeading) string {
	if len(path) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, h := range path {
		level := h.level
		if level > 6 {
			level = 6
		}
		sb.WriteString(strings.Repeat("#", level))
		sb.WriteString(" ")
		sb.WriteString(h.text)
		sb.WriteString("\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

func dominantKind(segs []mdSegment) string {
	if len(segs) == 0 {
		return ""
	}
	if len(segs) == 1 {
		return segs[0].kind
	}
	return "section"
}

func allAtomic(segs []mdSegment) bool {
	for _, s := range segs {
		if !s.atomic {
			return false
		}
	}
	return len(segs) > 0
}
