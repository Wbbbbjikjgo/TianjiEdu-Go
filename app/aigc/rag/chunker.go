package rag

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Chunk 文档块（向量化和检索的最小单元）
type Chunk struct {
	ID        string            `json:"id"`         // 唯一标识（SHA256哈希）
	Content   string            `json:"content"`    // 块文本内容
	Source    string            `json:"source"`     // 来源文件名
	Question  string            `json:"question"`   // 原始问题（如果是QA格式）
	Section   string            `json:"section"`    // 所属章节
	Metadata  map[string]string `json:"metadata"`   // 额外元数据
}

// Chunker Markdown文档分块器
type Chunker struct {
	maxChunkSize int // 最大块大小（字符数）
}

// NewChunker 创建分块器
func NewChunker(maxChunkSize int) *Chunker {
	if maxChunkSize <= 0 {
		maxChunkSize = 800
	}
	return &Chunker{maxChunkSize: maxChunkSize}
}

// questionRegex 匹配 #### Q数字: 问题标题 或 ### Q数字: 问题标题
var questionRegex = regexp.MustCompile(`(?m)^#{3,4}\s+(Q\d+[:：].+)$`)

// headerRegex 匹配 ## 或 ### 章节标题
var headerRegex = regexp.MustCompile(`(?m)^#{2,3}\s+(.+)$`)

// ChunkMarkdown 将Markdown文件按Q&A分块
// 每个Q&A对作为一个独立的chunk
func (c *Chunker) ChunkMarkdown(filePath string) ([]Chunk, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	content := string(data)
	fileName := filepath.Base(filePath)

	// 按问题标题分割文档
	matches := questionRegex.FindAllStringIndex(content, -1)
	if len(matches) == 0 {
		// 没有Q&A格式，按段落分块
		return c.chunkByParagraph(content, fileName), nil
	}

	var chunks []Chunk
	currentSection := ""

	for i, loc := range matches {
		start := loc[0]

		// 提取当前section（从文件开头到当前Q之间的最近章节标题）
		if i == 0 {
			currentSection = c.extractSection(content[:start])
		}

		// 获取当前Q的文本块（从当前Q到下一个Q或文件末尾）
		var chunkText string
		if i+1 < len(matches) {
			chunkText = content[start:matches[i+1][0]]
		} else {
			chunkText = content[start:]
		}

		// 提取问题文本
		question := strings.TrimSpace(content[loc[0]:loc[1]])
		// 去掉 ### 或 #### 前缀
		question = regexp.MustCompile(`^#{3,4}\s+`).ReplaceAllString(question, "")

		chunks = append(chunks, Chunk{
			ID:       generateChunkID(fileName, question),
			Content:  strings.TrimSpace(chunkText),
			Source:   fileName,
			Question: question,
			Section:  currentSection,
			Metadata: map[string]string{
				"source":  fileName,
				"section": currentSection,
			},
		})

		// 更新section
		if section := c.extractSection(content[:start]); section != "" {
			currentSection = section
		}
	}

	return chunks, nil
}

// chunkByParagraph 按段落分块（非QA格式的文档）
func (c *Chunker) chunkByParagraph(content, fileName string) []Chunk {
	paragraphs := strings.Split(content, "\n\n")
	var chunks []Chunk
	var current strings.Builder

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		if current.Len()+len(para)+2 > c.maxChunkSize && current.Len() > 0 {
			text := strings.TrimSpace(current.String())
			chunks = append(chunks, Chunk{
				ID:      generateChunkID(fileName, text[:min(100, len(text))]),
				Content: text,
				Source:  fileName,
				Section: c.extractSection(text),
				Metadata: map[string]string{
					"source": fileName,
				},
			})
			current.Reset()
		}
		current.WriteString(para)
		current.WriteString("\n\n")
	}

	// 处理最后一个块
	if current.Len() > 0 {
		text := strings.TrimSpace(current.String())
		chunks = append(chunks, Chunk{
			ID:      generateChunkID(fileName, text[:min(100, len(text))]),
			Content: text,
			Source:  fileName,
			Section: c.extractSection(text),
			Metadata: map[string]string{
				"source": fileName,
			},
		})
	}

	return chunks
}

// extractSection 提取文本中最后一个 ## 或 ### 标题
func (c *Chunker) extractSection(text string) string {
	matches := headerRegex.FindAllStringSubmatch(text, -1)
	if len(matches) > 0 {
		return strings.TrimSpace(matches[len(matches)-1][1])
	}
	return ""
}

// generateChunkID 生成唯一的块ID（基于SHA256哈希）
func generateChunkID(source, content string) string {
	h := sha256.New()
	h.Write([]byte(source + ":" + content))
	return fmt.Sprintf("%x", h.Sum(nil))[:16]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
