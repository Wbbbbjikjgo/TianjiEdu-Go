package rag

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func chunk(t *testing.T, name string, data []byte, mime string, maxTokens int) []Chunk {
	t.Helper()
	c := NewChunker(maxTokens)
	chunks, err := c.ChunkData(name, data, mime)
	if err != nil {
		t.Fatalf("chunk %s: %v", name, err)
	}
	return chunks
}

func TestMarkdownHeadingInheritanceAndAtomicBlocks(t *testing.T) {
	md := "# 第1章\n\n简介。\n\n## 1.1 安装\n\n这里是安装正文。\n\n" +
		"```go\nfunc main() {\n\tprintln(\"hi\")\n}\n```\n\n" +
		"| 名称 | 说明 |\n|---|---|\n| Go | 语言 |\n| Java | 语言 |\n"
	chunks := chunk(t, "guide.md", []byte(md), "text/markdown", 512)

	var code, table *Chunk
	for i := range chunks {
		ch := &chunks[i]
		if strings.Contains(ch.Content, "func main()") {
			code = ch
		}
		if strings.Contains(ch.Content, "| 名称 | 说明 |") {
			table = ch
		}
	}
	if code == nil || !code.Atomic {
		t.Fatalf("code block should be atomic and complete, got %+v", code)
	}
	if !strings.Contains(code.Content, "\tprintln(\"hi\")") || !strings.Contains(code.Content, "}") {
		t.Fatalf("code block was truncated: %q", code.Content)
	}
	if table == nil || !table.Atomic {
		t.Fatalf("table should be atomic, got %+v", table)
	}
	if !strings.Contains(table.Content, "| Go | 语言 |") || !strings.Contains(table.Content, "| Java | 语言 |") {
		t.Fatalf("table rows were split: %q", table.Content)
	}
	// 标题路径继承
	for _, ch := range chunks {
		if strings.Contains(ch.Content, "这里是安装正文") {
			if strings.Join(ch.SectionPath, "/") != "第1章/1.1 安装" {
				t.Fatalf("section path not inherited: %+v", ch.SectionPath)
			}
		}
	}
}

func TestOversizeRecursiveAndShortMerge(t *testing.T) {
	long := strings.Repeat("这是一个用于测试超长段落递归降级的句子。", 40)
	md := "# 长章节\n\n" + long + "\n"
	chunks := chunk(t, "long.md", []byte(md), "text/markdown", 40)
	if len(chunks) < 2 {
		t.Fatalf("expected oversized section to be split, got %d chunks", len(chunks))
	}
	for _, ch := range chunks {
		if ch.TokenCount > 40*2 {
			t.Fatalf("chunk still too large: %d tokens", ch.TokenCount)
		}
	}

	short := "# 短章节\n\n第一段。\n\n第二段。\n"
	merged := chunk(t, "short.md", []byte(short), "text/markdown", 512)
	if len(merged) != 1 {
		t.Fatalf("short paragraphs in same section should merge, got %d chunks", len(merged))
	}
}

func TestCSVHeaderRepeated(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("id,name,score\n")
	for i := 0; i < 40; i++ {
		sb.WriteString("1,课程名称,90\n")
	}
	chunks := chunk(t, "data.csv", []byte(sb.String()), "text/csv", 60)
	if len(chunks) < 2 {
		t.Fatalf("expected multiple csv chunks, got %d", len(chunks))
	}
	for i, ch := range chunks {
		if !strings.HasPrefix(ch.Content, "| id | name | score |") {
			t.Fatalf("chunk %d missing repeated header: %q", i, ch.Content)
		}
		if ch.ContentType != "table" {
			t.Fatalf("chunk %d contentType=%q", i, ch.ContentType)
		}
	}
}

func TestJSONKeyPath(t *testing.T) {
	data := []byte(`{"course":{"id":1,"name":"Go"},"tags":["a","b","c"],"list":[1,2,3,4,5,6,7,8,9,10]}`)
	chunks := chunk(t, "data.json", data, "application/json", 20)
	found := false
	for _, ch := range chunks {
		if strings.Contains(ch.Metadata["keyPath"], "$.course") || strings.Contains(strings.Join(ch.SectionPath, "."), "course") {
			found = true
		}
	}
	if !found {
		t.Fatalf("json key path metadata missing: %+v", chunks)
	}
}

func TestCodeFunctionBoundaries(t *testing.T) {
	src := `package demo

// A 做A
func A() {
	println("a")
}

func B() {
	println("b")
}
`
	chunks := chunk(t, "demo.go", []byte(src), "text/x-go", 512)
	if len(chunks) < 2 {
		t.Fatalf("expected function-level chunks, got %d: %+v", len(chunks), chunks)
	}
	var a, b bool
	for _, ch := range chunks {
		if ch.Section == "A" && strings.Contains(ch.Content, "func A()") {
			a = true
			if strings.Contains(ch.Content, "func B()") {
				t.Fatalf("function A chunk leaked function B")
			}
		}
		if ch.Section == "B" && strings.Contains(ch.Content, "func B()") {
			b = true
		}
		if ch.Metadata["package"] != "demo" {
			t.Fatalf("package metadata missing: %+v", ch.Metadata)
		}
	}
	if !a || !b {
		t.Fatalf("function boundaries not respected: %+v", chunks)
	}
}

func TestHTMLAndYAMLAndPDFFallback(t *testing.T) {
	htmlDoc := `<html><head><style>body{}</style></head><body>
<h1>标题</h1><p>正文一。</p><table><tr><td>A</td><td>B</td></tr></table>
<script>alert(1)</script></body></html>`
	chunks := chunk(t, "a.html", []byte(htmlDoc), "text/html", 512)
	joined := ""
	for _, ch := range chunks {
		joined += ch.Content
	}
	if strings.Contains(joined, "alert(1)") || strings.Contains(joined, "body{}") {
		t.Fatalf("html noise not stripped: %q", joined)
	}
	if !strings.Contains(joined, "| A | B |") {
		t.Fatalf("html table not preserved: %q", joined)
	}

	yamlDoc := "name: 天机学堂\nversion: 1.0\n\nserver:\n  port: 8094\n  host: localhost\n"
	yamlChunks := chunk(t, "a.yaml", []byte(yamlDoc), "application/yaml", 512)
	if len(yamlChunks) < 2 {
		t.Fatalf("yaml should split by top-level keys, got %d", len(yamlChunks))
	}
	if yamlChunks[0].Section != "name" {
		t.Fatalf("unexpected yaml section: %+v", yamlChunks)
	}

	pdfChunks := chunk(t, "scan.pdf", []byte("%PDF-1.4 not a real pdf"), "application/pdf", 512)
	if len(pdfChunks) != 1 || pdfChunks[0].Metadata["needsOcr"] != "true" {
		t.Fatalf("pdf without text layer should be marked needsOcr: %+v", pdfChunks)
	}
}

func TestDocxAndXLSXParsing(t *testing.T) {
	docx := buildDocx(t)
	chunks := chunk(t, "a.docx", docx, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", 512)
	var hasHeading, hasTable bool
	for _, ch := range chunks {
		if strings.Join(ch.SectionPath, "/") == "第一章" {
			hasHeading = true
		}
		if ch.ContentType == "table" && strings.Contains(ch.Content, "| A | B |") {
			hasTable = true
		}
	}
	if !hasHeading || !hasTable {
		t.Fatalf("docx parsing failed: %+v", chunks)
	}

	xlsx := buildXLSX(t)
	chunks = chunk(t, "a.xlsx", xlsx, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", 512)
	if len(chunks) == 0 {
		t.Fatal("xlsx produced no chunks")
	}
	if chunks[0].Section != "课程" {
		t.Fatalf("xlsx sheet name not preserved: %+v", chunks[0])
	}
	if !strings.Contains(chunks[0].Content, "| id | name |") || !strings.Contains(chunks[0].Content, "| 1 | Go |") {
		t.Fatalf("xlsx header/rows wrong: %q", chunks[0].Content)
	}
}

func buildDocx(t *testing.T) []byte {
	t.Helper()
	doc := `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>第一章</w:t></w:r></w:p>
<w:p><w:r><w:t>这是正文。</w:t></w:r></w:p>
<w:tbl><w:tr><w:tc><w:p><w:r><w:t>A</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>B</w:t></w:r></w:p></w:tc></w:tr></w:tbl>
</w:body></w:document>`
	return zipBytes(t, map[string]string{"word/document.xml": doc})
}

func buildXLSX(t *testing.T) []byte {
	t.Helper()
	workbook := `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="课程" sheetId="1" r:id="rId1"/></sheets></workbook>`
	rels := `<Relationships><Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`
	shared := `<sst><si><t>id</t></si><si><t>name</t></si><si><t>1</t></si><si><t>Go</t></si></sst>`
	sheet := `<worksheet><sheetData>
<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>
<row r="2"><c r="A2" t="s"><v>2</v></c><c r="B2" t="s"><v>3</v></c></row>
</sheetData></worksheet>`
	return zipBytes(t, map[string]string{
		"xl/workbook.xml":              workbook,
		"xl/_rels/workbook.xml.rels":   rels,
		"xl/sharedStrings.xml":         shared,
		"xl/worksheets/sheet1.xml":     sheet,
	})
}

func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}
