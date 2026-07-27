package skill

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// Skill 是一个 .md 指令文件，教子Agent如何完成特定任务
// 例如：课程推荐流程.md、购买引导.md、代码审查.md
type Skill struct {
	Name        string `json:"name"`        // 技能名称（文件名去掉.md）
	FileName    string `json:"fileName"`    // 文件名
	Description string `json:"description"` // 描述（从md第一行提取）
	Content     string `json:"content"`     // 完整md内容
	Source      string `json:"source"`      // 来源（url / local）
	InstalledAt int64  `json:"installedAt"` // 安装时间
}

// Manager 技能管理器（管理.md技能文件的安装、列表、读取、删除）
type Manager struct {
	mu       sync.RWMutex
	dataDir  string
	skills   map[string]*Skill
	client   *http.Client
}

var globalManager *Manager

// InitManager 初始化技能管理器
func InitManager(dataDir string) *Manager {
	if dataDir == "" {
		dataDir = "app/aigc/skills/data"
	}
	// 确保目录存在
	os.MkdirAll(dataDir, 0755)

	m := &Manager{
		dataDir: dataDir,
		skills:  make(map[string]*Skill),
		client:  &http.Client{Timeout: 30 * time.Second},
	}
	globalManager = m

	// 加载已有的技能文件
	m.loadFromDisk()
	return m
}

// GetManager 获取全局技能管理器
func GetManager() *Manager {
	return globalManager
}

// loadFromDisk 从磁盘加载所有.md技能文件
func (m *Manager) loadFromDisk() {
	files, err := os.ReadDir(m.dataDir)
	if err != nil {
		return
	}
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".md") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(m.dataDir, f.Name()))
		if err != nil {
			continue
		}
		name := strings.TrimSuffix(f.Name(), ".md")
		m.skills[name] = &Skill{
			Name:        name,
			FileName:    f.Name(),
			Description: extractDescription(string(content)),
			Content:     string(content),
			Source:      "local",
			InstalledAt: time.Now().UnixMilli(),
		}
	}
	logx.Infof("[Skill] 从磁盘加载了 %d 个技能文件", len(m.skills))
}

// InstallFromURL 从URL安装技能（下载.md文件）
func (m *Manager) InstallFromURL(ctx context.Context, url string) (*Skill, error) {
	// 下载内容
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取内容失败: %w", err)
	}

	content := string(body)

	// 从URL或内容中提取技能名称
	name := extractNameFromURL(url)
	if name == "" {
		name = extractNameFromContent(content)
	}
	if name == "" {
		name = fmt.Sprintf("skill_%d", time.Now().Unix())
	}

	return m.Install(name, content, url)
}

// Install 安装技能（保存.md文件）
func (m *Manager) Install(name, content, source string) (*Skill, error) {
	// 清理名称
	name = sanitizeName(name)
	fileName := name + ".md"

	// 写入磁盘
	filePath := filepath.Join(m.dataDir, fileName)
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return nil, fmt.Errorf("保存技能文件失败: %w", err)
	}

	skill := &Skill{
		Name:        name,
		FileName:    fileName,
		Description: extractDescription(content),
		Content:     content,
		Source:      source,
		InstalledAt: time.Now().UnixMilli(),
	}

	m.mu.Lock()
	m.skills[name] = skill
	m.mu.Unlock()

	logx.Infof("[Skill] 安装技能: %s (来源: %s)", name, source)
	return skill, nil
}

// List 列出所有已安装技能
func (m *Manager) List() []*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()

	list := make([]*Skill, 0, len(m.skills))
	for _, s := range m.skills {
		// 列表不返回完整内容（节省带宽）
		list = append(list, &Skill{
			Name:        s.Name,
			FileName:    s.FileName,
			Description: s.Description,
			Source:      s.Source,
			InstalledAt: s.InstalledAt,
		})
	}
	return list
}

// Get 获取技能完整内容
func (m *Manager) Get(name string) (*Skill, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.skills[name]
	return s, ok
}

// Delete 删除技能
func (m *Manager) Delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.skills[name]
	if !ok {
		return fmt.Errorf("技能不存在: %s", name)
	}

	os.Remove(filepath.Join(m.dataDir, s.FileName))
	delete(m.skills, name)
	logx.Infof("[Skill] 删除技能: %s", name)
	return nil
}

// MatchSkills 根据用户问题匹配相关技能（关键词匹配）
func (m *Manager) MatchSkills(question string) []*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var matched []*Skill
	q := strings.ToLower(question)
	for _, s := range m.skills {
		// 检查技能名称和描述中的关键词
		if strings.Contains(q, strings.ToLower(s.Name)) ||
			containsAnyKeyword(q, s.Content) {
			matched = append(matched, s)
		}
	}
	return matched
}

// GetRelevantContent 获取与问题相关的技能指导内容（给子Agent看）
func (m *Manager) GetRelevantContent(question string) string {
	matched := m.MatchSkills(question)
	if len(matched) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("=== 可用技能指导 ===\n")
	for _, s := range matched {
		sb.WriteString(fmt.Sprintf("\n【技能: %s】\n%s\n", s.Name, s.Content))
	}
	return sb.String()
}

// ===== 辅助函数 =====

func extractDescription(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// 跳过标题和空行
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "---") {
			continue
		}
		if len([]rune(line)) > 50 {
			return string([]rune(line)[:50]) + "..."
		}
		return line
	}
	return "无描述"
}

func extractNameFromURL(url string) string {
	// 从URL路径中提取文件名
	parts := strings.Split(url, "/")
	if len(parts) == 0 {
		return ""
	}
	last := parts[len(parts)-1]
	last = strings.TrimSuffix(last, ".md")
	last = strings.TrimSuffix(last, ".markdown")
	// 去掉查询参数
	if idx := strings.Index(last, "?"); idx > 0 {
		last = last[:idx]
	}
	return last
}

func extractNameFromContent(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			name := strings.TrimPrefix(line, "# ")
			return sanitizeName(name)
		}
	}
	return ""
}

func sanitizeName(name string) string {
	// 只保留字母、数字、中文、下划线、连字符
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, "\\", "-")
	if len([]rune(name)) > 30 {
		name = string([]rune(name)[:30])
	}
	return name
}

func containsAnyKeyword(question, content string) bool {
	// 从内容中提取关键词进行匹配
	keywords := []string{"推荐", "购买", "课程", "订单", "学习", "考试", "复习", "代码", "部署", "搜索"}
	for _, kw := range keywords {
		if strings.Contains(content, kw) && strings.Contains(question, kw) {
			return true
		}
	}
	return false
}
