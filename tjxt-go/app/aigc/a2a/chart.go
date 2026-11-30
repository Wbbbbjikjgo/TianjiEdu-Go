package a2a

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// buildChartAgent 图表 Agent：生成 ECharts 配置 + QuickChart 图片链接（借鉴 ERP-AGENT chart_generator）
func buildChartAgent(reg *Registry, url string) {
	a := NewAgent("ChartAgent", "数据可视化：根据数据生成图表（bar/line/area/pie/doughnut）", "1.0.0")
	a.Register(&ToolSpec{
		Name:        "generate_chart",
		Description: "根据标签与数值生成图表，返回 ECharts 配置和可直接访问的图片链接",
		Tags:        []string{"chart", "visualization"},
		Risk:        "read",
		Required:    []string{"chart_type", "labels", "values"},
		Parameters: map[string]any{
			"chart_type": map[string]any{"type": "string", "description": "bar/line/area/pie/doughnut"},
			"title":      map[string]any{"type": "string", "description": "图表标题"},
			"labels":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			"values":     map[string]any{"type": "array", "items": map[string]any{"type": "number"}},
		},
	}, func(ctx context.Context, p map[string]any) (any, error) {
		chartType := strings.ToLower(pStr(p, "chart_type"))
		title := pStr(p, "title")
		labels := pStringList(p, "labels")
		values := pFloatList(p, "values")
		if len(labels) == 0 || len(values) == 0 {
			return nil, fmt.Errorf("缺少图表数据（labels/values）")
		}
		switch chartType {
		case "bar", "line", "area", "pie", "doughnut":
		default:
			chartType = "bar"
		}

		option := buildEChartsOption(chartType, title, labels, values)
		chartURL := buildQuickChartURL(chartType, title, labels, values)
		return map[string]any{
			"chartType": chartType,
			"title":     title,
			"labels":    labels,
			"values":    values,
			"echarts":   option,
			"chartUrl":  chartURL,
			"imageUrl":  chartURL,
		}, nil
	})
	reg.Register("chart", a, url)
}

func buildEChartsOption(chartType, title string, labels []string, values []float64) map[string]any {
	base := map[string]any{"title": map[string]any{"text": title, "left": "center"}}
	switch chartType {
	case "pie", "doughnut":
		data := make([]map[string]any, 0, len(labels))
		for i, label := range labels {
			v := 0.0
			if i < len(values) {
				v = values[i]
			}
			data = append(data, map[string]any{"name": label, "value": v})
		}
		series := map[string]any{"type": "pie", "radius": "65%", "data": data}
		if chartType == "doughnut" {
			series["radius"] = []string{"40%", "70%"}
		}
		base["series"] = []map[string]any{series}
		base["tooltip"] = map[string]any{"trigger": "item"}
		base["legend"] = map[string]any{"bottom": 0}
	default:
		seriesType := "bar"
		series := map[string]any{"type": seriesType, "data": values}
		if chartType == "line" || chartType == "area" {
			series["type"] = "line"
			series["smooth"] = true
		}
		if chartType == "area" {
			series["areaStyle"] = map[string]any{}
		}
		base["tooltip"] = map[string]any{"trigger": "axis"}
		base["xAxis"] = map[string]any{"type": "category", "data": labels}
		base["yAxis"] = map[string]any{"type": "value"}
		base["series"] = []map[string]any{series}
	}
	return base
}

func buildQuickChartURL(chartType, title string, labels []string, values []float64) string {
	jsType := chartType
	switch chartType {
	case "area":
		jsType = "line"
	case "bar", "line", "pie", "doughnut":
	default:
		jsType = "bar"
	}
	datasets := []map[string]any{{"label": title, "data": values}}
	if chartType == "area" {
		datasets[0]["fill"] = true
	}
	cfg := map[string]any{
		"type": jsType,
		"data": map[string]any{"labels": labels, "datasets": datasets},
		"options": map[string]any{
			"plugins": map[string]any{"title": map[string]any{"display": title != "", "text": title}},
		},
	}
	raw, _ := json.Marshal(cfg)
	return "https://quickchart.io/chart?w=900&h=500&c=" + url.QueryEscape(string(raw))
}

func pStringList(p map[string]any, key string) []string {
	switch v := p[key].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, fmt.Sprintf("%v", item))
		}
		return out
	case string:
		parts := strings.Split(v, ",")
		out := make([]string, 0, len(parts))
		for _, s := range parts {
			out = append(out, strings.TrimSpace(s))
		}
		return out
	}
	return nil
}

func pFloatList(p map[string]any, key string) []float64 {
	switch v := p[key].(type) {
	case []float64:
		return v
	case []any:
		out := make([]float64, 0, len(v))
		for _, item := range v {
			switch n := item.(type) {
			case float64:
				out = append(out, n)
			case int:
				out = append(out, float64(n))
			case int64:
				out = append(out, float64(n))
			case string:
				if f, err := strconv.ParseFloat(n, 64); err == nil {
					out = append(out, f)
				}
			}
		}
		return out
	case string:
		parts := strings.Split(v, ",")
		out := make([]float64, 0, len(parts))
		for _, s := range parts {
			if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
				out = append(out, f)
			}
		}
		return out
	}
	return nil
}
