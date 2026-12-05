package rag

import (
	"context"
	"regexp"
	"strings"
)

// CodeSplitter 代码文件按语法结构切分：优先函数/类/方法边界，
// 一个 chunk 尽量是完整的函数或类；注释与紧邻代码保持同块；
// 超长函数由 NormalizeChunks 按语句块（空行/段落）继续切分。
type CodeSplitter struct{}

func (CodeSplitter) Name() string { return "code" }

func (CodeSplitter) CanHandle(ext, mime string) bool {
	switch ext {
	case ".go", ".py", ".js", ".jsx", ".ts", ".tsx", ".java", ".c", ".cc", ".cpp", ".h", ".hpp",
		".rs", ".rb", ".php", ".cs", ".kt", ".kts", ".scala", ".swift", ".sh", ".bash", ".zsh", ".sql":
		return true
	}
	m := strings.ToLower(mime)
	return strings.Contains(m, "javascript") || strings.Contains(m, "typescript") ||
		strings.Contains(m, "java") || strings.Contains(m, "python") || strings.Contains(m, "x-go") ||
		strings.HasPrefix(m, "text/x-")
}

var (
	codeFuncRe     = regexp.MustCompile(`^func\s+(?:\([^)]*\)\s*)?(\w+)`)
	codeTypeRe     = regexp.MustCompile(`^type\s+(\w+)\s+(?:struct|interface)\b`)
	codeDefRe      = regexp.MustCompile(`^\s*(?:def|class)\s+(\w+)`)
	codeJSNamedRe  = regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?(?:function|class|interface|enum)\s+(\w+)`)
	codeMethodRe   = regexp.MustCompile(`^\s*(?:public|private|protected|static|final|abstract|override|virtual|synchronized|native|friend|inline|constexpr|extern|\s)*[\w<>\[\],?*&:]+\s+(\w+)\s*\([^;]*\)\s*(?:\{|$)`)
	codeGenericRe  = regexp.MustCompile(`^\s*(?:func|def|class|interface|enum|function|struct|impl|trait|module)\s+(\w+)`)
	codePackageRe  = regexp.MustCompile(`(?m)^\s*package\s+([A-Za-z_]\w*)`)
	codeCommentRe  = regexp.MustCompile(`^\s*(//|#|/\*|\*|--|;)`)
)

func (CodeSplitter) Split(_ context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	text := strings.ReplaceAll(src.Text(), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	pkg := ""
	if m := codePackageRe.FindStringSubmatch(text); len(m) == 2 {
		pkg = m[1]
	}

	boundaries := findCodeBoundaries(src.Ext(), lines)
	if len(boundaries) == 0 {
		// 不是可识别结构，退化为纯文本切分
		chunks, _ := TextSplitter{}.Split(context.Background(), src, opts)
		for i := range chunks {
			chunks[i].ContentType = "code"
		}
		return chunks, nil
	}

	var chunks []Chunk
	for bi, start := range boundaries {
		// 把紧邻的注释（连续注释块）并入当前单元
		cStart := start
		for cStart > 0 {
			prev := strings.TrimSpace(lines[cStart-1])
			if prev == "" {
				break
			}
			if codeCommentRe.MatchString(lines[cStart-1]) {
				cStart--
				continue
			}
			break
		}
		end := len(lines)
		if bi+1 < len(boundaries) {
			end = boundaries[bi+1]
			// 去掉下一个单元前面的注释，避免重复
			for end > cStart && codeCommentRe.MatchString(lines[end-1]) {
				end--
			}
		}
		// 去掉尾部空行
		for end > cStart && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		if end <= cStart {
			continue
		}
		body := strings.Join(lines[cStart:end], "\n")
		name := codeUnitName(lines[start])
		if name == "" {
			name = "unit"
		}
		sectionPath := []string{name}
		meta := map[string]string{}
		if pkg != "" {
			meta["package"] = pkg
		}
		chunks = append(chunks, Chunk{
			Content: body, Source: src.Name, Section: name, SectionPath: sectionPath,
			LineStart: cStart + 1, LineEnd: end, ContentType: "code", Metadata: meta,
		})
	}
	if len(chunks) == 0 {
		chunks = append(chunks, Chunk{Content: text, Source: src.Name, ContentType: "code",
			LineStart: 1, LineEnd: len(lines)})
	}
	return chunks, nil
}

func findCodeBoundaries(ext string, lines []string) []int {
	var out []int
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if isCodeBoundary(ext, line) {
			if len(out) == 0 || i != out[len(out)-1] {
				out = append(out, i)
			}
		}
	}
	return out
}

func isCodeBoundary(ext, line string) bool {
	switch ext {
	case ".go":
		return strings.HasPrefix(line, "func ") || codeTypeRe.MatchString(line)
	case ".py":
		return codeDefRe.MatchString(line)
	case ".js", ".jsx", ".ts", ".tsx":
		return codeJSNamedRe.MatchString(line) || strings.HasPrefix(strings.TrimSpace(line), "export const ") && strings.Contains(line, "=>")
	case ".java", ".kt", ".kts", ".cs", ".scala", ".swift", ".c", ".cc", ".cpp", ".h", ".hpp", ".rs":
		if codeJSNamedRe.MatchString(line) || codeGenericRe.MatchString(line) {
			return true
		}
		return codeMethodRe.MatchString(line)
	case ".rb", ".php":
		return codeDefRe.MatchString(line) || codeJSNamedRe.MatchString(line)
	case ".sh", ".bash", ".zsh":
		return strings.HasPrefix(line, "function ") || regexp.MustCompile(`^\w+\s*\(\)\s*\{`).MatchString(strings.TrimSpace(line))
	default:
		return codeGenericRe.MatchString(line)
	}
}

func codeUnitName(line string) string {
	for _, re := range []*regexp.Regexp{codeFuncRe, codeTypeRe, codeDefRe, codeJSNamedRe, codeGenericRe} {
		if m := re.FindStringSubmatch(line); len(m) == 2 && m[1] != "" {
			return m[1]
		}
	}
	if m := codeMethodRe.FindStringSubmatch(line); len(m) == 2 && m[1] != "" {
		return m[1]
	}
	return ""
}
