package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/zeromicro/go-zero/core/logx"
)

// Embedder 文本向量化接口（语义余弦匹配用）。未配置时使用本地 n-gram 哈希向量。
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

// SetChatModel 注入用于「LLM 优先挑选技能」的模型。
func (m *Manager) SetChatModel(cm model.ToolCallingChatModel) {
	m.mu.Lock()
	m.chatModel = cm
	m.mu.Unlock()
}

// SetEmbedder 注入语义向量模型（如 DashScope embedding）。
func (m *Manager) SetEmbedder(e Embedder) {
	m.mu.Lock()
	m.embedder = e
	m.mu.Unlock()
}

// MatchSkills 根据用户问题匹配技能（LLM 优先 → 余弦语义 → 规则兜底）。
func (m *Manager) MatchSkills(question string) []*Skill {
	return m.MatchSkillsCtx(context.Background(), question)
}

// MatchSkillsCtx 分级匹配：
//  1. LLM 判断需要哪个技能（最准确，理解意图）
//  2. 用户问题/操作 与 技能描述 的余弦语义相似度
//  3. 名称/关键词规则兜底
func (m *Manager) MatchSkillsCtx(ctx context.Context, question string) []*Skill {
	all := m.snapshot()
	if len(all) == 0 || strings.TrimSpace(question) == "" {
		return nil
	}

	// 1) LLM 挑选
	if matched := m.matchByLLM(ctx, question, all); len(matched) > 0 {
		logx.Infof("[Skill] LLM 选中技能: %v", names(matched))
		return matched
	}

	// 2) 余弦语义相似度
	if matched := m.matchByCosine(ctx, question, all); len(matched) > 0 {
		logx.Infof("[Skill] 余弦匹配技能: %v", names(matched))
		return matched
	}

	// 3) 规则兜底
	var matched []*Skill
	q := strings.ToLower(question)
	for _, s := range all {
		if strings.Contains(q, strings.ToLower(s.Name)) || containsAnyKeyword(q, s.Content) {
			matched = append(matched, s)
		}
	}
	if len(matched) > 0 {
		logx.Infof("[Skill] 规则匹配技能: %v", names(matched))
	}
	return matched
}

// GetRelevantContent 获取与问题相关的技能指导内容（真正注入到 Agent 上下文）。
func (m *Manager) GetRelevantContent(question string) string {
	return m.GetRelevantContentCtx(context.Background(), question)
}

func (m *Manager) GetRelevantContentCtx(ctx context.Context, question string) string {
	matched := m.MatchSkillsCtx(ctx, question)
	return RenderSkills(matched)
}

// RenderSkills 把技能渲染为提示词片段。
func RenderSkills(matched []*Skill) string {
	if len(matched) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("=== 已为你匹配到的技能指导（按需参考，不要全部照搬）===\n")
	for _, s := range matched {
		sb.WriteString(fmt.Sprintf("\n【技能: %s】%s\n%s\n", s.Name, s.Description, s.Content))
	}
	return sb.String()
}

func (m *Manager) snapshot() []*Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Skill, 0, len(m.skills))
	for _, s := range m.skills {
		out = append(out, s)
	}
	return out
}

// ===== 1) LLM 挑选 =====

func (m *Manager) matchByLLM(ctx context.Context, question string, all []*Skill) []*Skill {
	m.mu.RLock()
	cm := m.chatModel
	m.mu.RUnlock()
	if cm == nil {
		return nil
	}

	var catalog strings.Builder
	for _, s := range all {
		catalog.WriteString(fmt.Sprintf("- %s: %s\n", s.Name, s.Description))
	}
	prompt := fmt.Sprintf(`你是技能选择器。下面是可用技能清单：
%s
用户请求：%s

请判断需要加载哪些技能来完成该请求（只输出技能名，最多2个，不需要则返回空数组）。
严格只返回 JSON：{"skills":["技能名"]}`, catalog.String(), question)

	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你只输出 JSON。"),
		schema.UserMessage(prompt),
	})
	if err != nil || resp == nil {
		return nil
	}
	content := resp.Content
	start, end := strings.Index(content, "{"), strings.LastIndex(content, "}")
	if start < 0 || end <= start {
		return nil
	}
	var out struct {
		Skills []string `json:"skills"`
	}
	if err := json.Unmarshal([]byte(content[start:end+1]), &out); err != nil {
		return nil
	}
	var matched []*Skill
	for _, name := range out.Skills {
		for _, s := range all {
			if s.Name == name {
				matched = append(matched, s)
			}
		}
	}
	return matched
}

// ===== 2) 余弦语义匹配 =====

func (m *Manager) matchByCosine(ctx context.Context, question string, all []*Skill) []*Skill {
	qvec, err := m.embed(ctx, question)
	if err != nil || len(qvec) == 0 {
		return nil
	}
	type scored struct {
		s     *Skill
		score float64
	}
	var ranked []scored
	for _, s := range all {
		target := s.Name + " " + s.Description
		svec, err := m.embedCached(ctx, s.Name, target)
		if err != nil {
			continue
		}
		ranked = append(ranked, scored{s: s, score: cosine(qvec, svec)})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })

	const threshold = 0.15
	const maxPick = 2
	var out []*Skill
	for _, r := range ranked {
		if r.score < threshold {
			break
		}
		out = append(out, r.s)
		if len(out) >= maxPick {
			break
		}
	}
	return out
}

func (m *Manager) clearEmbedCache() {
	m.cacheMu.Lock()
	m.embedCache = make(map[string][]float64)
	m.cacheMu.Unlock()
}

func (m *Manager) embedCached(ctx context.Context, key, text string) ([]float64, error) {
	m.cacheMu.Lock()
	if v, ok := m.embedCache[key]; ok {
		m.cacheMu.Unlock()
		return v, nil
	}
	m.cacheMu.Unlock()

	v, err := m.embed(ctx, text)
	if err != nil {
		return nil, err
	}
	m.cacheMu.Lock()
	if m.embedCache == nil {
		m.embedCache = make(map[string][]float64)
	}
	m.embedCache[key] = v
	m.cacheMu.Unlock()
	return v, nil
}

func (m *Manager) embed(ctx context.Context, text string) ([]float64, error) {
	m.mu.RLock()
	e := m.embedder
	m.mu.RUnlock()
	if e != nil {
		return e.Embed(ctx, text)
	}
	return localEmbed(text), nil
}

// localEmbed 本地大小 256 维 n-gram 哈希向量（中文按字、英文按词），无需外部 API。
func localEmbed(text string) []float64 {
	const dim = 256
	vec := make([]float64, dim)
	lower := strings.ToLower(strings.TrimSpace(text))
	runes := []rune(lower)
	// 字符 bigram
	for i := 0; i+1 < len(runes); i++ {
		idx := int(hashRunePair(runes[i], runes[i+1])) % dim
		vec[idx] += 1
	}
	// 英文单词
	for _, w := range strings.FieldsFunc(lower, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	}) {
		if len(w) < 2 {
			continue
		}
		idx := int(hashString(w)) % dim
		vec[idx] += 1.5
	}
	// L2 归一化
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	if norm > 0 {
		norm = math.Sqrt(norm)
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec
}

func hashRunePair(a, b rune) uint32 {
	return hashString(string([]rune{a, b}))
}

func hashString(s string) uint32 {
	var h uint32 = 2166136261
	for _, r := range s {
		h ^= uint32(r)
		h *= 16777619
	}
	return h
}

func cosine(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func names(list []*Skill) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		out = append(out, s.Name)
	}
	return out
}
