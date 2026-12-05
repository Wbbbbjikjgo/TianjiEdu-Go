package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

// ===== 结构感知文档切分 =====
//
// 统一入口按扩展名/MIME 分发到不同 Splitter；每个 Splitter 遵循：
//   先按语义结构切大段 → 超长递归降级(结构→段落→句子→硬切) → 过短向后合并
//   切分边界不得截断句子/表格行/代码块；代码块与表格视为原子单元。
// 每个 Chunk 携带结构化元数据：标题路径、页码/行号范围、内容类型、序号、token 数、父块 ID。
// 策略通过 Splitter 接口 + 注册表实现，新增文件类型无需改主流程。

// Tokenizer 文本 token 计数接口。生产可注入目标 embedding 模型的分词器；
// 默认使用 HeuristicTokenizer（中文按字、英文按 ~4 字符 ≈ 1 token）近似。
type Tokenizer interface {
	Count(text string) int
}

// HeuristicTokenizer 无需外部依赖的近似分词器。
type HeuristicTokenizer struct{}

func (HeuristicTokenizer) Count(text string) int {
	if text == "" {
		return 0
	}
	tokens := 0
	latinRun := 0
	flushLatin := func() {
		if latinRun > 0 {
			tokens += (latinRun + 3) / 4
			latinRun = 0
		}
	}
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Han, r):
			flushLatin()
			tokens++
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			latinRun++
		default:
			flushLatin()
			if r == '\n' {
				tokens++
			}
		}
	}
	flushLatin()
	if tokens == 0 {
		tokens = 1
	}
	return tokens
}

var defaultTokenizer Tokenizer = HeuristicTokenizer{}

// EstimateTokens 使用默认分词器估算 token 数。
func EstimateTokens(text string) int { return defaultTokenizer.Count(text) }

// Chunk 文档块（向量化和检索的最小单元）。
type Chunk struct {
	ID       string `json:"id"`       // 稳定唯一标识（SHA256）
	Content  string `json:"content"`  // 块文本内容
	Source   string `json:"source"`   // 来源文件名
	Question string `json:"question"` // 原始问题（如果是QA格式）
	Section  string `json:"section"`  // 所属章节（末级标题）

	// ===== 结构化元数据（供检索时父子回溯 / 上下文拼接）=====
	SectionPath []string `json:"sectionPath,omitempty"` // 完整标题路径（如 ["第1章","1.1 安装"]）
	PageStart   int      `json:"pageStart,omitempty"`
	PageEnd     int      `json:"pageEnd,omitempty"`
	LineStart   int      `json:"lineStart,omitempty"`
	LineEnd     int      `json:"lineEnd,omitempty"`
	ContentType string   `json:"contentType,omitempty"` // heading/paragraph/code/table/list/json/...
	Seq         int      `json:"seq"`
	TokenCount  int      `json:"tokenCount"`
	ParentID    string   `json:"parentId,omitempty"` // 同一章节/文件的父块 ID，便于回溯拼接
	Atomic      bool     `json:"atomic,omitempty"`   // 原子块（代码/表格），超长也不拆

	Metadata map[string]string `json:"metadata"` // 额外元数据（扁平字符串，便于写入向量库）
}

// Source 待切分文档。
type Source struct {
	Path string
	Name string
	MIME string
	Data []byte
}

// Ext 返回小写扩展名（含点），如 ".md"。
func (s Source) Ext() string {
	if e := strings.ToLower(filepath.Ext(s.Name)); e != "" {
		return e
	}
	return strings.ToLower(filepath.Ext(s.Path))
}

// Text 返回 UTF-8 文本。
func (s Source) Text() string { return string(s.Data) }

// SplitOptions 切分参数。
type SplitOptions struct {
	MaxTokens int
	MinTokens int
	Overlap   int
	Tokenizer Tokenizer
}

func (o SplitOptions) normalized() SplitOptions {
	if o.MaxTokens <= 0 {
		o.MaxTokens = 512
	}
	if o.MinTokens <= 0 {
		o.MinTokens = o.MaxTokens / 8
	}
	if o.MinTokens > o.MaxTokens/2 {
		o.MinTokens = o.MaxTokens / 2
	}
	if o.Overlap < 0 {
		o.Overlap = 0
	}
	if o.Overlap >= o.MaxTokens {
		o.Overlap = o.MaxTokens / 5
	}
	if o.Tokenizer == nil {
		o.Tokenizer = defaultTokenizer
	}
	return o
}

func (o SplitOptions) count(s string) int { return o.Tokenizer.Count(s) }

// Splitter 文件类型切分策略接口。
type Splitter interface {
	Name() string
	// CanHandle 根据扩展名或 MIME 判断是否处理该文件。
	CanHandle(ext, mime string) bool
	// Split 执行切分。实现应返回已完成结构切分的块，长度归一化由 Chunker 统一处理。
	Split(ctx context.Context, src Source, opts SplitOptions) ([]Chunk, error)
}

// SplitterRegistry 可注册的切分策略工厂。
type SplitterRegistry struct {
	splitters []Splitter
}

// NewSplitterRegistry 返回已注册全部内置策略的注册表。
func NewSplitterRegistry() *SplitterRegistry {
	r := &SplitterRegistry{}
	r.Register(MarkdownSplitter{})
	r.Register(PDFSplitter{})
	r.Register(DocxSplitter{})
	r.Register(HTMLSplitter{})
	r.Register(CodeSplitter{})
	r.Register(CSVSplitter{})
	r.Register(XLSXSplitter{})
	r.Register(JSONSplitter{})
	r.Register(YAMLSplitter{})
	r.Register(TextSplitter{}) // 兜底放最后
	return r
}

// Register 注册策略（后注册的优先级更高，但兜底策略需谨慎）。
func (r *SplitterRegistry) Register(s Splitter) { r.splitters = append(r.splitters, s) }

// Splitters 返回当前注册的策略（用于可视化/调试）。
func (r *SplitterRegistry) Splitters() []Splitter { return r.splitters }

// For 选择能处理该文件的策略，找不到时返回 TextSplitter。
func (r *SplitterRegistry) For(ext, mime string) Splitter {
	for _, s := range r.splitters {
		if s.Name() == "text" {
			continue
		}
		if s.CanHandle(ext, mime) {
			return s
		}
	}
	return TextSplitter{}
}

// Split 选策略并执行切分 + 统一归一化。
func (r *SplitterRegistry) Split(ctx context.Context, src Source, opts SplitOptions) ([]Chunk, error) {
	opts = opts.normalized()
	sp := r.For(src.Ext(), src.MIME)
	chunks, err := sp.Split(ctx, src, opts)
	if err != nil {
		return nil, err
	}
	chunks = NormalizeChunks(chunks, opts)
	return finalizeChunks(chunks, src, opts), nil
}

// Chunker 对外统一入口：保留原有 NewChunker/ChunkMarkdown 兼容，同时支持任意文件类型。
type Chunker struct {
	opts SplitOptions
	reg  *SplitterRegistry
}

// NewChunker 创建分块器。maxChunkSize 作为最大 token 数（<=0 时取 512）。
func NewChunker(maxChunkSize int) *Chunker {
	if maxChunkSize <= 0 {
		maxChunkSize = 512
	}
	return &Chunker{
		opts: SplitOptions{MaxTokens: maxChunkSize, MinTokens: maxChunkSize / 8, Overlap: maxChunkSize / 10},
		reg:  NewSplitterRegistry(),
	}
}

// WithOptions 覆盖切分参数（如注入真实分词器/调整 overlap）。
func (c *Chunker) WithOptions(opts SplitOptions) *Chunker {
	o := opts.normalized()
	if o.MaxTokens == 512 && c.opts.MaxTokens > 0 {
		// 未显式给 MaxTokens 时沿用已有值
		if opts.MaxTokens <= 0 {
			o.MaxTokens = c.opts.MaxTokens
			o.MinTokens = c.opts.MinTokens
			o.Overlap = c.opts.Overlap
		}
	}
	c.opts = o
	return c
}

// Registry 暴露注册表，便于新增文件类型策略。
func (c *Chunker) Registry() *SplitterRegistry { return c.reg }

// ChunkMarkdown 兼容旧接口：强制使用 Markdown 策略。
func (c *Chunker) ChunkMarkdown(filePath string) ([]Chunk, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}
	src := Source{Path: filePath, Name: filepath.Base(filePath), Data: data, MIME: "text/markdown"}
	opts := c.opts.normalized()
	chunks, err := MarkdownSplitter{}.Split(context.Background(), src, opts)
	if err != nil {
		return nil, err
	}
	return finalizeChunks(NormalizeChunks(chunks, opts), src, opts), nil
}

// ChunkFile 按扩展名/MIME 自适应切分文件。
func (c *Chunker) ChunkFile(filePath string) ([]Chunk, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}
	return c.ChunkData(filePath, data, mimeByExt(filepath.Ext(filePath)))
}

// ChunkData 直接切分内存中的文档内容。
func (c *Chunker) ChunkData(filePath string, data []byte, mime string) ([]Chunk, error) {
	src := Source{Path: filePath, Name: filepath.Base(filePath), Data: data, MIME: mime}
	return c.reg.Split(context.Background(), src, c.opts)
}

// ===== 统一长度归一化 =====

// NormalizeChunks 统一处理：超长递归降级切分、过短向后合并、同层级内重叠。
func NormalizeChunks(chunks []Chunk, opts SplitOptions) []Chunk {
	opts = opts.normalized()
	var expanded []Chunk
	for _, ch := range chunks {
		if ch.Atomic || opts.count(ch.Content) <= opts.MaxTokens {
			expanded = append(expanded, ch)
			continue
		}
		expanded = append(expanded, splitByStructure(ch, opts)...)
	}

	var merged []Chunk
	for i := 0; i < len(expanded); i++ {
		cur := expanded[i]
		if cur.Atomic || opts.count(cur.Content) >= opts.MinTokens {
			merged = append(merged, cur)
			continue
		}
		// 过短：尝试与紧邻同层级块合并
		if len(merged) > 0 {
			prev := &merged[len(merged)-1]
			if sameLevel(prev.SectionPath, cur.SectionPath) && !prev.Atomic &&
				opts.count(prev.Content)+opts.count(cur.Content) <= opts.MaxTokens {
				prev.Content = joinText(prev.Content, cur.Content)
				prev.LineEnd = maxInt(prev.LineEnd, cur.LineEnd)
				prev.PageEnd = maxInt(prev.PageEnd, cur.PageEnd)
				continue
			}
		}
		if i+1 < len(expanded) {
			next := &expanded[i+1]
			if sameLevel(cur.SectionPath, next.SectionPath) && !next.Atomic &&
				opts.count(cur.Content)+opts.count(next.Content) <= opts.MaxTokens {
				next.Content = joinText(cur.Content, next.Content)
				next.LineStart = minPositive(next.LineStart, cur.LineStart)
				next.PageStart = minPositive(next.PageStart, cur.PageStart)
				continue
			}
		}
		merged = append(merged, cur)
	}

	// 同层级内部重叠：只从同 SectionPath 的前一块尾部带一小段到当前块。
	for i := 1; i < len(merged); i++ {
		if opts.Overlap <= 0 || merged[i].Atomic || merged[i-1].Atomic {
			continue
		}
		if !sameLevel(merged[i].SectionPath, merged[i-1].SectionPath) {
			continue
		}
		overlapText := tailForOverlap(merged[i-1].Content, opts.Overlap, opts.Tokenizer)
		if overlapText == "" || strings.HasPrefix(merged[i].Content, overlapText) {
			continue
		}
		merged[i].Content = overlapText + "\n" + merged[i].Content
	}
	return merged
}

// splitByStructure 超长块递归降级：段落 → 句子 → 硬切。
func splitByStructure(ch Chunk, opts SplitOptions) []Chunk {
	pieces := splitParagraphs(ch.Content)
	if len(pieces) <= 1 {
		pieces = splitSentences(ch.Content)
	}
	if len(pieces) <= 1 {
		return hardSplitChunk(ch, opts)
	}
	var out []Chunk
	var buf strings.Builder
	flush := func() {
		if strings.TrimSpace(buf.String()) == "" {
			return
		}
		c := ch
		c.Content = strings.TrimSpace(buf.String())
		c.Atomic = false
		out = append(out, c)
		buf.Reset()
	}
	for _, p := range pieces {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if buf.Len() > 0 && opts.count(buf.String())+opts.count(p) > opts.MaxTokens {
			flush()
		}
		if opts.count(p) > opts.MaxTokens {
			flush()
			sub := splitParagraphs(p)
			if len(sub) <= 1 {
				sub = splitSentences(p)
			}
			for _, s := range sub {
				c := ch
				c.Content = s
				if opts.count(s) > opts.MaxTokens {
					out = append(out, hardSplitChunk(c, opts)...)
				} else if strings.TrimSpace(s) != "" {
					out = append(out, c)
				}
			}
			continue
		}
		if buf.Len() > 0 {
			buf.WriteString("\n\n")
		}
		buf.WriteString(p)
	}
	flush()
	if len(out) == 0 {
		return hardSplitChunk(ch, opts)
	}
	return out
}

func hardSplitChunk(ch Chunk, opts SplitOptions) []Chunk {
	maxTokens := opts.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 512
	}
	var out []Chunk
	var buf []rune
	flush := func() {
		if len(buf) == 0 {
			return
		}
		c := ch
		c.Content = strings.TrimSpace(string(buf))
		c.Atomic = false
		if c.Content != "" {
			out = append(out, c)
		}
		buf = buf[:0]
	}
	for _, r := range []rune(ch.Content) {
		buf = append(buf, r)
		if opts.Tokenizer.Count(string(buf)) >= maxTokens {
			// 尽量在句末/换行处断开
			flush()
		}
	}
	flush()
	return out
}

// ===== 元数据/ID/父子关系 =====

func finalizeChunks(chunks []Chunk, src Source, opts SplitOptions) []Chunk {
	name := src.Name
	if name == "" {
		name = filepath.Base(src.Path)
	}
	for i := range chunks {
		ch := &chunks[i]
		if ch.Source == "" {
			ch.Source = name
		}
		ch.Seq = i + 1
		ch.TokenCount = opts.count(ch.Content)
		if ch.Section == "" && len(ch.SectionPath) > 0 {
			ch.Section = ch.SectionPath[len(ch.SectionPath)-1]
		}
		if ch.ParentID == "" {
			ch.ParentID = parentIDFor(ch.Source, ch.SectionPath)
		}
		if ch.Metadata == nil {
			ch.Metadata = map[string]string{}
		}
		putMeta(ch.Metadata, "source", ch.Source)
		putMeta(ch.Metadata, "section", ch.Section)
		putMeta(ch.Metadata, "sectionPath", strings.Join(ch.SectionPath, " > "))
		putMeta(ch.Metadata, "contentType", ch.ContentType)
		putMeta(ch.Metadata, "seq", fmt.Sprintf("%d", ch.Seq))
		putMeta(ch.Metadata, "tokens", fmt.Sprintf("%d", ch.TokenCount))
		putMeta(ch.Metadata, "parentId", ch.ParentID)
		if ch.LineStart > 0 {
			putMeta(ch.Metadata, "lineStart", fmt.Sprintf("%d", ch.LineStart))
			putMeta(ch.Metadata, "lineEnd", fmt.Sprintf("%d", ch.LineEnd))
		}
		if ch.PageStart > 0 {
			putMeta(ch.Metadata, "pageStart", fmt.Sprintf("%d", ch.PageStart))
			putMeta(ch.Metadata, "pageEnd", fmt.Sprintf("%d", ch.PageEnd))
		}
		if ch.ID == "" {
			ch.ID = stableID(ch.Source, ch.SectionPath, ch.Content, ch.Seq)
		}
	}
	return chunks
}

func stableID(source string, sectionPath []string, content string, seq int) string {
	h := sha256.New()
	h.Write([]byte(source))
	h.Write([]byte{0})
	h.Write([]byte(strings.Join(sectionPath, "/")))
	h.Write([]byte{0})
	h.Write([]byte(content))
	h.Write([]byte{0})
	h.Write([]byte(fmt.Sprintf("%d", seq)))
	return hex.EncodeToString(h.Sum(nil))
}

func parentIDFor(source string, sectionPath []string) string {
	h := sha256.New()
	h.Write([]byte(source))
	h.Write([]byte{0})
	h.Write([]byte(strings.Join(sectionPath, "/")))
	return hex.EncodeToString(h.Sum(nil))[:24]
}

func putMeta(m map[string]string, k, v string) {
	if v != "" {
		m[k] = v
	}
}

// ===== 共享文本工具 =====

func sameLevel(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func joinText(a, b string) string {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "\n\n" + b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minPositive(a, b int) int {
	if a <= 0 {
		return b
	}
	if b <= 0 {
		return a
	}
	if a < b {
		return a
	}
	return b
}

// splitParagraphs 按空行分段（不破坏段内结构）。
func splitParagraphs(text string) []string {
	raw := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n")
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// splitSentences 按中英文句末标点切句，避免截断句子。
func splitSentences(text string) []string {
	var out []string
	var buf []rune
	runes := []rune(text)
	for i, r := range runes {
		buf = append(buf, r)
		if r == '。' || r == '！' || r == '？' || r == '.' || r == '!' || r == '?' {
			// 英文句点后接数字（如 1.1）不算句末
			if r == '.' && i+1 < len(runes) && unicode.IsDigit(runes[i+1]) {
				continue
			}
			out = append(out, strings.TrimSpace(string(buf)))
			buf = buf[:0]
		}
	}
	if strings.TrimSpace(string(buf)) != "" {
		out = append(out, strings.TrimSpace(string(buf)))
	}
	if len(out) == 0 {
		return []string{strings.TrimSpace(text)}
	}
	return out
}

// tailForOverlap 取尾部约 overlap 个 token 的文本（近似：中文按 2 字符/token，英文按 4 字符/token）。
func tailForOverlap(text string, overlapTokens int, tk Tokenizer) string {
	if overlapTokens <= 0 || text == "" {
		return ""
	}
	runes := []rune(text)
	approx := overlapTokens * 2
	if approx > len(runes) {
		approx = len(runes)
	}
	if approx <= 0 {
		return ""
	}
	tail := string(runes[len(runes)-approx:])
	// 尽量从行/句边界开始，避免把一句话切成两半
	if idx := strings.LastIndexAny(tail, "\n。！？.!?"); idx >= 0 && idx+1 < len(tail) {
		tail = tail[idx+1:]
	}
	return strings.TrimSpace(tail)
}

func mimeByExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".md", ".markdown":
		return "text/markdown"
	case ".txt", ".log":
		return "text/plain"
	case ".pdf":
		return "application/pdf"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".html", ".htm":
		return "text/html"
	case ".csv":
		return "text/csv"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".json":
		return "application/json"
	case ".yaml", ".yml":
		return "application/yaml"
	default:
		return "application/octet-stream"
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
