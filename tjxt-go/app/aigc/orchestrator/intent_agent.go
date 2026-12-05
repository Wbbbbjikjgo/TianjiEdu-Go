package orchestrator

import (
	"context"

	"tjxt/app/aigc/apitools"
	"tjxt/app/aigc/core"

	"github.com/cloudwego/eino/components/model"
)

// IntentSlotAgent 专门负责「意图识别 + 槽位缺失检测」的 Agent：
//   - 先识别后端模块，再定位该模块的 API 路由（工具），再抽取/校验该路由需要的参数
//   - 支持一次输入包含多个意图/多个工具（复杂任务）
//   - 输出缺失字段，供 eino 中断后前端弹窗补槽
type IntentSlotAgent struct {
	rec   *core.IntentRecognizer
	tools *apitools.Registry
}

func NewIntentSlotAgent(cm model.ToolCallingChatModel, tools *apitools.Registry) *IntentSlotAgent {
	rec := core.NewIntentRecognizer(cm)
	if tools != nil {
		rec.SetTools(tools.Routes())
	}
	return &IntentSlotAgent{rec: rec, tools: tools}
}

// Recognize 分层识别（模块→接口→参数），返回多意图计划与缺失槽位。
func (a *IntentSlotAgent) Recognize(ctx context.Context, text string, slots map[string]any) core.IntentResult {
	return a.rec.RecognizeTools(ctx, text, slots)
}

// MissingFor 重新校验某工具在给定参数下还缺哪些必填项（补槽恢复时用）。
func (a *IntentSlotAgent) MissingFor(tool string, params map[string]any) []string {
	return a.rec.MissingFor(tool, params)
}

// Normalize 单数/复数 ID 自动对齐。
func (a *IntentSlotAgent) Normalize(tool string, params map[string]any) {
	a.rec.Normalize(tool, params)
}

// PlanSummaries 返回计划中要执行的操作（接口说明），用于与技能描述做相关性匹配。
func (a *IntentSlotAgent) PlanSummaries(ir core.IntentResult) []string {
	out := make([]string, 0, len(ir.Tools))
	for _, t := range ir.Tools {
		if a.tools != nil {
			if rt, ok := a.tools.Route(t.Tool); ok {
				out = append(out, rt.Summary)
				continue
			}
		}
		out = append(out, t.Tool)
	}
	return out
}
