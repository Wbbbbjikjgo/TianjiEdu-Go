package core

import (
	"testing"
)

func TestSlotFillerCoversManyParams(t *testing.T) {
	f := NewSlotFiller()

	cases := []struct {
		text string
		want map[string]any
	}{
		{"把课程12下架", map[string]any{"courseId": int64(12)}},
		{"订单号10001申请退款，原因是不想学了", map[string]any{"orderId": int64(10001), "refundReason": "不想学了"}},
		{"对比课程1,2,3的目录", map[string]any{"courseId": int64(1), "courseIds": []int64{1, 2, 3}}},
		{"手机号13800000001领取优惠券5", map[string]any{"phone": "13800000001", "cellPhone": "13800000001", "couponId": int64(5)}},
		{"第2页每页20条", map[string]any{"pageNo": 2, "pageSize": 20}},
		{"courseId=9 couponId:8 只看免费", map[string]any{"courseId": int64(9), "couponId": int64(8), "free": true}},
		{"搜索Java课程", map[string]any{"keyword": "Java"}},
		{"给角色3分配菜单4,5", map[string]any{"roleId": int64(3), "menuId": int64(4), "menuIds": []int64{4, 5}}},
		{"题目7,8的分数", map[string]any{"questionId": int64(7), "questionIds": []int64{7, 8}}},
		{"媒资33的播放签名", map[string]any{"mediaId": int64(33)}},
		{"用户6的状态改为禁用", map[string]any{"userId": int64(6)}},
	}
	for _, c := range cases {
		got := f.Fill(c.text)
		for k, want := range c.want {
			gv, ok := got[k]
			if !ok {
				t.Fatalf("%q: missing %s (got %v)", c.text, k, got)
			}
			if !valueEqual(gv, want) {
				t.Fatalf("%q: %s = %v, want %v", c.text, k, gv, want)
			}
		}
	}
}

func valueEqual(a, b any) bool {
	switch bt := b.(type) {
	case []int64:
		at, ok := a.([]int64)
		if !ok || len(at) != len(bt) {
			return false
		}
		for i := range at {
			if at[i] != bt[i] {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}

func TestBuildSlotFieldsCoversAllCatalogParams(t *testing.T) {
	// 直接从槽位元数据反推：任意参数都应能生成非空 label/type 字段。
	for name := range slotMeta {
		fields := BuildSlotFields([]string{name})
		if len(fields) != 1 {
			t.Fatalf("%s: field not built", name)
		}
		f := fields[0]
		if f.Label == "" || f.Type == "" {
			t.Fatalf("%s: incomplete field %+v", name, f)
		}
	}
}
