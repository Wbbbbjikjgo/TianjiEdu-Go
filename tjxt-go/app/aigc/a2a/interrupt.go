package a2a

import "fmt"

// buildSupplementInterrupt 生成结构化补参表单（对应 ERP-AGENT 的 SupplementForm）
func buildSupplementInterrupt(agent, skill string, spec *ToolSpec, missing []string) *Interrupt {
	fields := make([]FormField, 0, len(missing))
	for _, key := range missing {
		ft := "text"
		help := ""
		placeholder := ""
		if raw, ok := spec.Parameters[key]; ok {
			if m, ok := raw.(map[string]any); ok {
				if t, ok := m["type"].(string); ok {
					switch t {
					case "integer", "number":
						ft = "number"
					case "boolean":
						ft = "confirm"
					}
				}
				if d, ok := m["description"].(string); ok {
					help = d
				}
				if d, ok := m["placeholder"].(string); ok {
					placeholder = d
				}
			}
		}
		if placeholder == "" {
			placeholder = "请输入" + slotLabel(key)
		}
		fields = append(fields, FormField{
			Key: key, Label: slotLabel(key), Type: ft, Required: true, Help: help, Placeholder: placeholder,
		})
	}
	return &Interrupt{
		Type:        "supplement",
		Title:       "需要补充信息",
		Description: fmt.Sprintf("执行「%s」还需要以下信息，请补充。", skill),
		Agent:       agent,
		Skill:       skill,
		Missing:     missing,
		Fields:      fields,
	}
}

// buildApprovalInterrupt 生成敏感操作确认（对应 ERP-AGENT 的 ApprovalCard）
func buildApprovalInterrupt(agent, skill string, spec *ToolSpec) *Interrupt {
	risk := spec.Risk
	if risk == "" {
		risk = "danger"
	}
	return &Interrupt{
		Type:        "approval",
		Title:       "敏感操作确认",
		Description: fmt.Sprintf("「%s（%s）」属于 %s 级操作，可能涉及支付或隐私，请确认是否继续。", skill, spec.Description, risk),
		Agent:       agent,
		Skill:       skill,
		Action:      skill,
		Risk:        risk,
	}
}
