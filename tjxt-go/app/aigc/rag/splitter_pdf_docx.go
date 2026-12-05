package rag

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// ===== PDF =====

// PDFSplitter 优先用布局解析（pdftotext -layout，等价于 pdfplumber/PyMuPDF 的文本层）：
// 按版面块切分，识别并剥离页眉页脚/页码，表格整体成块，跨页续接段落合并，
// 扫描件无文本层时降级并标记 needsOcr。
type PDFSplitter struct{}

func (PDFSplitter) Name() string { return "pdf" }

func (PDFSplitter) CanHandle(ext, mime string) bool {
	return ext == ".pdf" || strings.Contains(strings.ToLower(mime), "pdf")
}

var pdfPageNoRe = regexp.MustCompile(`^(?:\d+|第\s*\d+\s*页|Page\s+\d+(?:\s+of\s+\d+)?)$`)

func (PDFSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	text, err := pdfExtractText(src)
	if err != nil || strings.TrimSpace(text) == "" {
		return pdfScanFallback(src), nil
	}
	pages := strings.Split(text, "\f")
	if len(pages) > 0 && strings.TrimSpace(pages[len(pages)-1]) == "" {
		pages = pages[:len(pages)-1]
	}
	pages = stripPdfHeadersFooters(pages)

	total := 0
	for _, p := range pages {
		total += len([]rune(strings.TrimSpace(p)))
	}
	if len(pages) > 0 && total/len(pages) < 20 {
		return pdfScanFallback(src), nil
	}
	chunks := buildPageChunks(pages, src.Name, opts)
	if len(chunks) == 0 {
		return pdfScanFallback(src), nil
	}
	return chunks, nil
}

func pdfExtractText(src Source) (string, error) {
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		return "", fmt.Errorf("未安装 pdftotext")
	}
	tmp, err := os.CreateTemp("", "rag-pdf-*.pdf")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(src.Data); err != nil {
		tmp.Close()
		return "", err
	}
	tmp.Close()

	cmd := exec.Command(bin, "-layout", tmp.Name(), "-")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func pdfScanFallback(src Source) []Chunk {
	return []Chunk{{
		Content: "[PDF 无可抽取文本层，已按整篇占位并标记需要 OCR] " + src.Name,
		Source:  src.Name, ContentType: "pdf", Atomic: true,
		Metadata: map[string]string{"needsOcr": "true"},
	}}
}

func stripPdfHeadersFooters(pages []string) []string {
	if len(pages) == 0 {
		return pages
	}
	pageLines := make([][]string, len(pages))
	for i, p := range pages {
		pageLines[i] = strings.Split(strings.ReplaceAll(p, "\r\n", "\n"), "\n")
	}
	freq := map[string]int{}
	for _, lines := range pageLines {
		seen := map[string]bool{}
		for _, idx := range edgeIndexes(len(lines)) {
			t := strings.TrimSpace(lines[idx])
			if t != "" && !seen[t] {
				freq[t]++
				seen[t] = true
			}
		}
	}
	threshold := 2
	if len(pages) >= 4 {
		threshold = len(pages) / 2
	}
	out := make([]string, len(pages))
	for i, lines := range pageLines {
		var kept []string
		for _, line := range lines {
			t := strings.TrimSpace(line)
			if t == "" {
				kept = append(kept, line)
				continue
			}
			if pdfPageNoRe.MatchString(t) || freq[t] >= threshold {
				continue
			}
			kept = append(kept, line)
		}
		out[i] = strings.Join(kept, "\n")
	}
	return out
}

func edgeIndexes(n int) []int {
	if n <= 0 {
		return nil
	}
	idx := []int{0}
	if n > 1 {
		idx = append(idx, 1, n-1)
	}
	if n > 2 {
		idx = append(idx, n-2)
	}
	return idx
}

func buildPageChunks(pages []string, name string, opts SplitOptions) []Chunk {
	type seg struct {
		text        string
		page        int
		contentType string
		atomic      bool
	}
	var segs []seg
	incompletePrev := false
	for pi, page := range pages {
		pageNo := pi + 1
		lines := strings.Split(strings.ReplaceAll(page, "\r\n", "\n"), "\n")
		var para []string
		flushPara := func() {
			if strings.TrimSpace(strings.Join(para, "\n")) == "" {
				para = nil
				return
			}
			segs = append(segs, seg{text: strings.TrimSpace(strings.Join(para, "\n")), page: pageNo, contentType: "paragraph"})
			para = nil
		}
		i := 0
		for i < len(lines) {
			line := lines[i]
			t := strings.TrimSpace(line)
			if t == "" {
				flushPara()
				i++
				continue
			}
			if strings.Count(t, "|") >= 2 || strings.Contains(line, "\t") {
				flushPara()
				var tb strings.Builder
				for i < len(lines) {
					lt := strings.TrimSpace(lines[i])
					if lt == "" || !(strings.Count(lt, "|") >= 2 || strings.Contains(lines[i], "\t")) {
						break
					}
					tb.WriteString(lines[i])
					tb.WriteString("\n")
					i++
				}
				segs = append(segs, seg{text: strings.TrimRight(tb.String(), "\n"), page: pageNo, contentType: "table", atomic: true})
				continue
			}
			if len(para) == 0 && incompletePrev && len(segs) > 0 {
				segs[len(segs)-1].text += "\n" + line
				incompletePrev = false
				i++
				continue
			}
			para = append(para, line)
			i++
		}
		flushPara()
		if len(segs) > 0 {
			last := strings.TrimSpace(segs[len(segs)-1].text)
			if r := []rune(last); len(r) > 0 {
				incompletePrev = !strings.ContainsAny(string(r[len(r)-1]), "。！？.!?:：")
			}
		}
	}

	var chunks []Chunk
	var buf []seg
	flush := func() {
		if len(buf) == 0 {
			return
		}
		var texts []string
		pageStart, pageEnd := buf[0].page, buf[0].page
		contentType := "section"
		atomic := true
		for _, s := range buf {
			texts = append(texts, s.text)
			if s.page < pageStart {
				pageStart = s.page
			}
			if s.page > pageEnd {
				pageEnd = s.page
			}
			if !s.atomic {
				atomic = false
			}
		}
		if len(buf) == 1 {
			contentType = buf[0].contentType
		}
		chunks = append(chunks, Chunk{
			Content: strings.Join(texts, "\n\n"), Source: name,
			PageStart: pageStart, PageEnd: pageEnd, ContentType: contentType, Atomic: atomic,
		})
		buf = nil
	}

	for _, s := range segs {
		addTokens := opts.count(s.text)
		curTokens := 0
		for _, b := range buf {
			curTokens += opts.count(b.text)
		}
		if len(buf) > 0 && curTokens+addTokens > opts.MaxTokens {
			flush()
		}
		buf = append(buf, s)
	}
	flush()
	return chunks
}

// ===== DOCX =====

// DocxSplitter 解析 docx（zip + word/document.xml），按样式（Heading 1-6/正文/列表/表格）切分。
type DocxSplitter struct{}

func (DocxSplitter) Name() string { return "docx" }

func (DocxSplitter) CanHandle(ext, mime string) bool {
	return ext == ".docx" || strings.Contains(strings.ToLower(mime), "wordprocessingml")
}

var (
	docxBlockRe     = regexp.MustCompile(`(?s)<w:tbl\b.*?</w:tbl>|<w:p\b.*?</w:p>`)
	docxStyleRe     = regexp.MustCompile(`(?s)<w:pStyle[^>]*w:val="([^"]+)"`)
	docxTextRe      = regexp.MustCompile(`(?s)<w:t(?:\s[^>]*)?>(.*?)</w:t>`)
	docxTableRowRe  = regexp.MustCompile(`(?s)<w:tr\b.*?</w:tr>`)
	docxTableCellRe = regexp.MustCompile(`(?s)<w:tc\b.*?</w:tc>`)
	docxCaptionRe   = regexp.MustCompile(`^(?:图|表|Figure|Table)\s*\d+`)
	docxListRe      = regexp.MustCompile(`(?i)list|num`)
	docxHeadingRe   = regexp.MustCompile(`(?i)^(?:heading|标题)\s*([1-6])$`)
)

func (DocxSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	zr, err := zip.NewReader(bytes.NewReader(src.Data), int64(len(src.Data)))
	if err != nil {
		chunks, _ := TextSplitter{}.Split(context.Background(), src, opts)
		return chunks, nil
	}
	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		chunks, _ := TextSplitter{}.Split(context.Background(), src, opts)
		return chunks, nil
	}
	rc, err := docFile.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	raw, err := io.ReadAll(io.LimitReader(rc, 64<<20))
	if err != nil {
		return nil, err
	}

	var (
		stack  []mdHeading
		segs   []mdSegment
		chunks []Chunk
	)
	flush := func() {
		if len(segs) == 0 {
			return
		}
		path := append([]mdHeading(nil), stack...)
		chunks = append(chunks, buildMarkdownSection(path, segs, src.Name, opts)...)
		segs = segs[:0]
	}

	lineNo := 0
	for _, block := range docxBlockRe.FindAllString(string(raw), -1) {
		lineNo++
		if strings.HasPrefix(block, "<w:tbl") {
			text := docxTableText(block)
			if strings.TrimSpace(text) == "" {
				continue
			}
			segs = append(segs, mdSegment{kind: "table", text: text, startLine: lineNo, endLine: lineNo, atomic: true})
			continue
		}
		style := ""
		if m := docxStyleRe.FindStringSubmatch(block); len(m) == 2 {
			style = m[1]
		}
		text := docxParagraphText(block)
		if strings.TrimSpace(text) == "" {
			continue
		}
		if m := docxHeadingRe.FindStringSubmatch(style); len(m) == 2 {
			flush()
			level := int(m[1][0] - '0')
			for len(stack) > 0 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, mdHeading{level: level, text: strings.TrimSpace(text)})
			continue
		}
		kind := "paragraph"
		if docxListRe.MatchString(style) || strings.Contains(block, "<w:numPr") {
			kind = "list"
		}
		if docxCaptionRe.MatchString(strings.TrimSpace(text)) && len(segs) > 0 {
			segs[len(segs)-1].text += "\n" + text
			continue
		}
		segs = append(segs, mdSegment{kind: kind, text: text, startLine: lineNo, endLine: lineNo})
	}
	flush()
	if len(chunks) == 0 {
		chunks, _ = TextSplitter{}.Split(context.Background(), src, opts)
	}
	return chunks, nil
}

func docxParagraphText(block string) string {
	parts := docxTextRe.FindAllStringSubmatch(block, -1)
	var sb strings.Builder
	for _, p := range parts {
		if len(p) == 2 {
			sb.WriteString(p[1])
		}
	}
	return html.UnescapeString(strings.TrimSpace(sb.String()))
}

func docxTableText(block string) string {
	var rows []string
	for _, rm := range docxTableRowRe.FindAllString(block, -1) {
		var cells []string
		for _, cm := range docxTableCellRe.FindAllString(rm, -1) {
			cells = append(cells, docxParagraphText(cm))
		}
		if len(cells) > 0 {
			rows = append(rows, markdownRow(cells))
		}
	}
	return strings.Join(rows, "\n")
}

// 确保 filepath 被使用（PDF 临时文件路径工具预留）
var _ = filepath.Base
