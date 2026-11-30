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

// Skill 是一个完整的技能目录包
// 目录结构:
//
//	skill-name/
//	├── SKILL.md       ← 主指令文件（必须）
//	├── scripts/       ← 脚本文件（可选）
//	├── assets/        ← 模板/资源（可选）
//	└── ...            ← 其他文件
type Skill struct {
	Name        string   `json:"name"`        // 技能名称（目录名）
	DirPath     string   `json:"dirPath"`     // 目录绝对路径
	Description string   `json:"description"` // 描述（从SKILL.md提取）
	Content     string   `json:"content"`     // SKILL.md完整内容
	Files       []string `json:"files"`       // 目录下所有文件列表
	Scripts     []string `json:"scripts"`     // scripts/目录下的脚本文件
	Source      string   `json:"source"`      // 来源（url / local）
	InstalledAt int64    `json:"installedAt"` // 安装时间
}

// Manager 技能管理器（管理技能目录的安装、列表、读取、删除）
type Manager struct {
	mu      sync.RWMutex
	dataDir string
	skills  map[string]*Skill
	client  *http.Client
}

var globalManager *Manager

// InitManager 初始化技能管理器
func InitManager(dataDir string) *Manager {
	if dataDir == "" {
		dataDir = "app/aigc/skills"
	}
	os.MkdirAll(dataDir, 0755)

	m := &Manager{
		dataDir: dataDir,
		skills:  make(map[string]*Skill),
		client:  &http.Client{Timeout: 30 * time.Second},
	}
	globalManager = m

	m.loadFromDisk()
	return m
}

// GetManager 获取全局技能管理器
func GetManager() *Manager {
	return globalManager
}

// loadFromDisk 扫描skills目录，加载所有包含SKILL.md的子目录
func (m *Manager) loadFromDisk() {
	entries, err := os.ReadDir(m.dataDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			// 兼容旧版: 单独的.md文件也加载
			if strings.HasSuffix(entry.Name(), ".md") {
				m.loadLegacyMdFile(entry.Name())
			}
			continue
		}

		// 检查目录内是否有SKILL.md
		skillMdPath := filepath.Join(m.dataDir, entry.Name(), "SKILL.md")
		if _, err := os.Stat(skillMdPath); os.IsNotExist(err) {
			continue // 没有SKILL.md，跳过
		}

		s, err := m.loadSkillDir(entry.Name())
		if err != nil {
			logx.Errorf("[Skill] 加载技能目录失败 %s: %v", entry.Name(), err)
			continue
		}
		m.skills[s.Name] = s
	}

	logx.Infof("[Skill] 从磁盘加载了 %d 个技能", len(m.skills))
}

// loadSkillDir 加载一个技能目录
func (m *Manager) loadSkillDir(dirName string) (*Skill, error) {
	dirPath := filepath.Join(m.dataDir, dirName)
	skillMdPath := filepath.Join(dirPath, "SKILL.md")

	content, err := os.ReadFile(skillMdPath)
	if err != nil {
		return nil, err
	}

	s := &Skill{
		Name:        dirName,
		DirPath:     dirPath,
		Description: extractDescription(string(content)),
		Content:     string(content),
		Files:       make([]string, 0),
		Scripts:     make([]string, 0),
		Source:      "local",
		InstalledAt: time.Now().UnixMilli(),
	}

	// 扫描目录内所有文件
	filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		relPath, _ := filepath.Rel(dirPath, path)
		s.Files = append(s.Files, relPath)

		// 识别脚本文件
		if strings.HasPrefix(relPath, "scripts") || strings.HasPrefix(relPath, "scripts/") {
			s.Scripts = append(s.Scripts, relPath)
		}
		return nil
	})

	return s, nil
}

// loadLegacyMdFile 兼容旧版单独.md文件
func (m *Manager) loadLegacyMdFile(fileName string) {
	content, err := os.ReadFile(filepath.Join(m.dataDir, fileName))
	if err != nil {
		return
	}
	name := strings.TrimSuffix(fileName, ".md")
	m.skills[name] = &Skill{
		Name:        name,
		DirPath:     filepath.Join(m.dataDir, fileName),
		Description: extractDescription(string(content)),
		Content:     string(content),
		Files:       []string{fileName},
		Scripts:     nil,
		Source:      "local",
		InstalledAt: time.Now().UnixMilli(),
	}
}

// InstallFromURL 从URL安装技能（下载.md文件，创建目录结构）
func (m *Manager) InstallFromURL(ctx context.Context, url string) (*Skill, error) {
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
	name := extractNameFromURL(url)
	if name == "" {
		name = extractNameFromContent(content)
	}
	if name == "" {
		name = fmt.Sprintf("skill_%d", time.Now().Unix())
	}

	return m.Install(name, content, url)
}

// Install 安装技能（创建目录 + 写入SKILL.md）
func (m *Manager) Install(name, content, source string) (*Skill, error) {
	name = sanitizeName(name)

	// 创建技能目录
	skillDir := filepath.Join(m.dataDir, name)
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		return nil, fmt.Errorf("创建技能目录失败: %w", err)
	}

	// 写入SKILL.md
	skillMdPath := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(skillMdPath, []byte(content), 0644); err != nil {
		return nil, fmt.Errorf("保存SKILL.md失败: %w", err)
	}

	// 创建scripts目录（预留）
	os.MkdirAll(filepath.Join(skillDir, "scripts"), 0755)

	skill := &Skill{
		Name:        name,
		DirPath:     skillDir,
		Description: extractDescription(content),
		Content:     content,
		Files:       []string{"SKILL.md"},
		Scripts:     nil,
		Source:      source,
		InstalledAt: time.Now().UnixMilli(),
	}

	m.mu.Lock()
	m.skills[name] = skill
	m.mu.Unlock()

	logx.Infof("[Skill] 安装技能: %s -> %s (来源: %s)", name, skillDir, source)
	return skill, nil
}

// Reload 重新从磁盘加载技能（技能同步）
func (m *Manager) Reload() int {
	m.mu.Lock()
	m.skills = make(map[string]*Skill)
	m.mu.Unlock()
	m.loadFromDisk()
	return len(m.List())
}

// List 列出所有已安装技能
func (m *Manager) List() []*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()

	list := make([]*Skill, 0, len(m.skills))
	for _, s := range m.skills {
		list = append(list, &Skill{
			Name:        s.Name,
			DirPath:     s.DirPath,
			Description: s.Description,
			Files:       s.Files,
			Scripts:     s.Scripts,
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

// Delete 删除技能（删除整个目录）
func (m *Manager) Delete(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.skills[name]
	if !ok {
		return fmt.Errorf("技能不存在: %s", name)
	}

	os.RemoveAll(s.DirPath)
	delete(m.skills, name)
	logx.Infof("[Skill] 删除技能: %s", name)
	return nil
}

// MatchSkills 根据用户问题匹配相关技能
func (m *Manager) MatchSkills(question string) []*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var matched []*Skill
	q := strings.ToLower(question)
	for _, s := range m.skills {
		if strings.Contains(q, strings.ToLower(s.Name)) ||
			containsAnyKeyword(q, s.Content) {
			matched = append(matched, s)
		}
	}
	return matched
}

// GetRelevantContent 获取与问题相关的技能指导内容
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
	parts := strings.Split(url, "/")
	if len(parts) == 0 {
		return ""
	}
	last := parts[len(parts)-1]
	last = strings.TrimSuffix(last, ".md")
	last = strings.TrimSuffix(last, ".markdown")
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
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, "\\", "-")
	if len([]rune(name)) > 30 {
		name = string([]rune(name)[:30])
	}
	return name
}

func containsAnyKeyword(question, content string) bool {
	keywords := []string{"推荐", "购买", "课程", "订单", "学习", "考试", "复习", "代码", "部署", "搜索"}
	for _, kw := range keywords {
		if strings.Contains(content, kw) && strings.Contains(question, kw) {
			return true
		}
	}
	return false
}
