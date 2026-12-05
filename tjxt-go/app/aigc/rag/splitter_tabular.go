package rag

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"html"
	"io"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ===== CSV =====

// CSVSplitter 按行切分但把表头重复拼接到每个 chunk 前，避免一行数据被拆散。
type CSVSplitter struct{}

func (CSVSplitter) Name() string { return "csv" }

func (CSVSplitter) CanHandle(ext, mime string) bool {
	return ext == ".csv" || strings.Contains(strings.ToLower(mime), "csv")
}

func (CSVSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	r := csv.NewReader(strings.NewReader(strings.ReplaceAll(src.Text(), "\r\n", "\n")))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil || len(records) == 0 {
		chunks, _ := TextSplitter{}.Split(context.Background(), src, opts)
		return chunks, nil
	}
	header := records[0]
	return groupTabularRows(header, records[1:], src.Name, "csv", opts), nil
}

// ===== XLSX =====

// XLSXSplitter 解析 xlsx（zip + sharedStrings + worksheet XML），按行分组并保留 sheet 名与表头。
type XLSXSplitter struct{}

func (XLSXSplitter) Name() string { return "xlsx" }

func (XLSXSplitter) CanHandle(ext, mime string) bool {
	return ext == ".xlsx" || strings.Contains(strings.ToLower(mime), "spreadsheetml")
}

func (XLSXSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	zr, err := zip.NewReader(bytes.NewReader(src.Data), int64(len(src.Data)))
	if err != nil {
		return nil, fmt.Errorf("解析 xlsx 失败: %w", err)
	}
	files := map[string]*zip.File{}
	for _, f := range zr.File {
		files[f.Name] = f
	}
	shared := parseSharedStrings(files["xl/sharedStrings.xml"])
	sheetNames := parseWorkbookSheetNames(files)

	var sheetFiles []string
	for name := range files {
		if strings.HasPrefix(name, "xl/worksheets/") && strings.HasSuffix(name, ".xml") {
			sheetFiles = append(sheetFiles, name)
		}
	}
	sort.Strings(sheetFiles)
	if len(sheetFiles) == 0 {
		return nil, fmt.Errorf("xlsx 中没有 worksheet")
	}

	var chunks []Chunk
	for _, sf := range sheetFiles {
		data, err := readZipFile(files[sf])
		if err != nil {
			continue
		}
		rows := parseWorksheetRows(string(data), shared)
		if len(rows) == 0 {
			continue
		}
		sheet := sheetNames[sf]
		if sheet == "" {
			sheet = "Sheet" + strings.TrimSuffix(path.Base(sf), ".xml")
		}
		header := rows[0]
		chunks = append(chunks, groupTabularRows(header, rows[1:], src.Name, sheet, opts)...)
	}
	if len(chunks) == 0 {
		return nil, fmt.Errorf("xlsx 无有效行")
	}
	return chunks, nil
}

func groupTabularRows(header []string, rows [][]string, name, sheet string, opts SplitOptions) []Chunk {
	headerLine := markdownRow(header)
	sepLine := markdownSeparator(len(header))
	headerTokens := opts.count(headerLine) + opts.count(sepLine)

	var out []Chunk
	var buf []string
	startLine := 2
	flush := func(endLine int) {
		if len(buf) == 0 {
			return
		}
		content := headerLine + "\n" + sepLine + "\n" + strings.Join(buf, "\n")
		out = append(out, Chunk{
			Content: content, Source: name, Section: sheet, SectionPath: []string{sheet},
			LineStart: startLine, LineEnd: endLine, ContentType: "table", Atomic: true,
			Metadata: map[string]string{"sheet": sheet, "header": headerLine},
		})
		buf = buf[:0]
	}

	for i, row := range rows {
		line := markdownRow(row)
		// 精确判断加入当前行后是否超限（表头会重复到每个 chunk）
		newTotal := headerTokens + sumTokens(append(append([]string(nil), buf...), line), opts)
		if len(buf) > 0 && newTotal > opts.MaxTokens {
			flush(startLine + len(buf) - 1)
			startLine = i + 2
		}
		buf = append(buf, line)
	}
	flush(startLine + len(buf) - 1)
	if len(out) == 0 {
		out = append(out, Chunk{Content: headerLine, Source: name, Section: sheet, SectionPath: []string{sheet},
			LineStart: 1, LineEnd: 1, ContentType: "table", Atomic: true, Metadata: map[string]string{"sheet": sheet}})
	}
	return out
}

func sumTokens(lines []string, opts SplitOptions) int {
	n := 0
	for _, l := range lines {
		n += opts.count(l) + 1
	}
	return n
}

func markdownRow(cells []string) string {
	cleaned := make([]string, 0, len(cells))
	for _, c := range cells {
		c = strings.ReplaceAll(c, "|", "\\|")
		c = strings.ReplaceAll(c, "\n", " ")
		cleaned = append(cleaned, strings.TrimSpace(c))
	}
	return "| " + strings.Join(cleaned, " | ") + " |"
}

func markdownSeparator(n int) string {
	if n <= 0 {
		n = 1
	}
	parts := make([]string, n)
	for i := range parts {
		parts[i] = "---"
	}
	return "| " + strings.Join(parts, " | ") + " |"
}

// ===== xlsx 解析辅助 =====

var (
	xlsxSIRe     = regexp.MustCompile(`(?s)<si[^>]*>(.*?)</si>`)
	xlsxRowRe    = regexp.MustCompile(`(?s)<row[^>]*>(.*?)</row>`)
	xlsxCellRe   = regexp.MustCompile(`(?s)<c\b([^>]*)>(.*?)</c>`)
	xlsxVRe      = regexp.MustCompile(`(?s)<v[^>]*>(.*?)</v>`)
	xlsxTRe      = regexp.MustCompile(`(?s)<t[^>]*>(.*?)</t>`)
	xlsxAttrRRe  = regexp.MustCompile(`\br="([A-Z]+)\d+"`)
	xlsxAttrTRe  = regexp.MustCompile(`\bt="([^"]+)"`)
	xlsxSheetRe  = regexp.MustCompile(`(?s)<sheet\b([^>]*)/?>`)
	xlsxNameRe   = regexp.MustCompile(`\bname="([^"]*)"`)
	xlsxRelIDRe  = regexp.MustCompile(`\br:id="([^"]*)"`)
	xlsxRelRe    = regexp.MustCompile(`(?s)<Relationship\b([^>]*)/?>`)
	xlsxRelIdRe  = regexp.MustCompile(`\bId="([^"]*)"`)
	xlsxTargetRe = regexp.MustCompile(`\bTarget="([^"]*)"`)
)

func parseSharedStrings(f *zip.File) []string {
	if f == nil {
		return nil
	}
	data, err := readZipFile(f)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range xlsxSIRe.FindAllStringSubmatch(string(data), -1) {
		text := strings.Join(xlsxTexts(m[1]), "")
		out = append(out, html.UnescapeString(strings.TrimSpace(text)))
	}
	return out
}

func xlsxTexts(s string) []string {
	var out []string
	for _, m := range xlsxTRe.FindAllStringSubmatch(s, -1) {
		if len(m) == 2 {
			out = append(out, m[1])
		}
	}
	return out
}

func parseWorkbookSheetNames(files map[string]*zip.File) map[string]string {
	result := map[string]string{}
	wbFile := files["xl/workbook.xml"]
	relFile := files["xl/_rels/workbook.xml.rels"]
	if wbFile == nil {
		return result
	}
	wb, err := readZipFile(wbFile)
	if err != nil {
		return result
	}
	type sheetRef struct{ name, rid string }
	var sheets []sheetRef
	for _, m := range xlsxSheetRe.FindAllStringSubmatch(string(wb), -1) {
		name := xlsxNameRe.FindStringSubmatch(m[1])
		rid := xlsxRelIDRe.FindStringSubmatch(m[1])
		if len(name) == 2 && len(rid) == 2 {
			sheets = append(sheets, sheetRef{name: name[1], rid: rid[1]})
		}
	}
	ridToTarget := map[string]string{}
	if relFile != nil {
		if rel, err := readZipFile(relFile); err == nil {
			for _, m := range xlsxRelRe.FindAllStringSubmatch(string(rel), -1) {
				id := xlsxRelIdRe.FindStringSubmatch(m[1])
				t := xlsxTargetRe.FindStringSubmatch(m[1])
				if len(id) == 2 && len(t) == 2 {
					ridToTarget[id[1]] = strings.TrimPrefix(t[1], "/")
				}
			}
		}
	}
	for _, s := range sheets {
		target := ridToTarget[s.rid]
		if target == "" {
			continue
		}
		if !strings.HasPrefix(target, "xl/") {
			target = "xl/" + target
		}
		result[target] = s.name
	}
	return result
}

func parseWorksheetRows(xmlText string, shared []string) [][]string {
	var rows [][]string
	for _, rm := range xlsxRowRe.FindAllStringSubmatch(xmlText, -1) {
		rowXML := rm[1]
		cells := map[int]string{}
		maxCol := -1
		for _, cm := range xlsxCellRe.FindAllStringSubmatch(rowXML, -1) {
			attrs := cm[1]
			body := cm[2]
			col := -1
			if a := xlsxAttrRRe.FindStringSubmatch(attrs); len(a) == 2 {
				col = colIndex(a[1])
			}
			if col < 0 {
				col = maxCol + 1
			}
			if col > maxCol {
				maxCol = col
			}
			val := ""
			if t := xlsxAttrTRe.FindStringSubmatch(attrs); len(t) == 2 && t[1] == "s" {
				if v := xlsxVRe.FindStringSubmatch(body); len(v) == 2 {
					idx, _ := strconv.Atoi(strings.TrimSpace(v[1]))
					if idx >= 0 && idx < len(shared) {
						val = shared[idx]
					}
				}
			} else if v := xlsxVRe.FindStringSubmatch(body); len(v) == 2 {
				val = html.UnescapeString(v[1])
			} else {
				val = html.UnescapeString(strings.Join(xlsxTexts(body), ""))
			}
			cells[col] = strings.TrimSpace(val)
		}
		if maxCol < 0 {
			continue
		}
		row := make([]string, maxCol+1)
		for c, v := range cells {
			row[c] = v
		}
		empty := true
		for _, v := range row {
			if v != "" {
				empty = false
				break
			}
		}
		if !empty {
			rows = append(rows, row)
		}
	}
	return rows
}

func colIndex(letters string) int {
	n := 0
	for _, r := range strings.ToUpper(letters) {
		if r < 'A' || r > 'Z' {
			continue
		}
		n = n*26 + int(r-'A'+1)
	}
	return n - 1
}

func readZipFile(f *zip.File) ([]byte, error) {
	if f == nil {
		return nil, fmt.Errorf("file not found")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, 64<<20))
}
