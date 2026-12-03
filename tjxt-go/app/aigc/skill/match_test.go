package skill

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type fakeSkillModel struct {
	text string
}

func (f *fakeSkillModel) Generate(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage(f.text, nil), nil
}
func (f *fakeSkillModel) Stream(ctx context.Context, in []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return schema.StreamReaderFromArray([]*schema.Message{schema.AssistantMessage(f.text, nil)}), nil
}
func (f *fakeSkillModel) WithTools(t []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return f, nil
}

func newManagerWithBuySkill(t *testing.T) *Manager {
	t.Helper()
	m := InitManager(t.TempDir())
	_, err := m.Install("buy-guide", `# 购买课程指南
帮助用户完成课程购买流程，包括下单、支付、优惠券、订单查询。
步骤：1. 查询课程 2. 选择优惠券 3. 下单支付`, "test")
	if err != nil {
		t.Fatalf("install skill: %v", err)
	}
	return m
}

func TestCosineMatchWithoutLLM(t *testing.T) {
	m := newManagerWithBuySkill(t)
	matched := m.MatchSkillsCtx(context.Background(), "我想购买课程，怎么下单支付")
	if len(matched) == 0 {
		t.Fatal("cosine match should find buy-guide")
	}
	if matched[0].Name != "buy-guide" {
		t.Fatalf("expected buy-guide, got %v", names(matched))
	}
}

func TestLLMHasPriority(t *testing.T) {
	m := newManagerWithBuySkill(t)
	_, _ = m.Install("math-guide", `# 数学辅导
讲解高等数学题目`, "test")
	m.SetChatModel(&fakeSkillModel{text: `{"skills":["math-guide"]}`})

	matched := m.MatchSkillsCtx(context.Background(), "帮我买课程") // 关键词更像 buy-guide，但 LLM 选 math-guide
	if len(matched) != 1 || matched[0].Name != "math-guide" {
		t.Fatalf("LLM should take priority, got %v", names(matched))
	}
}

func TestGetRelevantContent(t *testing.T) {
	m := newManagerWithBuySkill(t)
	content := m.GetRelevantContentCtx(context.Background(), "购买课程流程")
	if !strings.Contains(content, "buy-guide") || !strings.Contains(content, "下单") {
		t.Fatalf("GetRelevantContent should inject skill: %s", content)
	}
}

// 按需加载：find_skill 工具内部用 GetRelevantContent，只有被调用时才返回技能内容。
func TestFindSkillToolOnDemand(t *testing.T) {
	m := newManagerWithBuySkill(t)
	var find tool.InvokableTool
	for _, tl := range SkillTools(m) {
		info, err := tl.Info(context.Background())
		if err == nil && info.Name == "find_skill" {
			find, _ = tl.(tool.InvokableTool)
		}
	}
	if find == nil {
		t.Fatal("find_skill tool not found")
	}
	res, err := find.InvokableRun(context.Background(), `{"question":"购买课程流程"}`)
	if err != nil {
		t.Fatalf("find_skill: %v", err)
	}
	if !strings.Contains(res, "buy-guide") || !strings.Contains(res, "下单") {
		t.Fatalf("find_skill should return matched skill on demand, got: %s", res)
	}
}
