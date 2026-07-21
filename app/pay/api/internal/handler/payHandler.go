package handler

import (
	"net/http"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// CreatePayOrder 创建支付订单（支付宝，代码正常写，不测试）
func CreatePayOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OrderID int64  `json:"orderId"`
			PayType int    `json:"payType"` // 1-支付宝 2-微信
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		// TODO: 对接支付宝/微信支付SDK
		response.OkWithData(w, r, map[string]string{
			"payUrl": "https://openapi.alipay.com/...（模拟支付链接）",
		})
	}
}

// PayCallback 支付回调（不测试）
func PayCallback(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: 处理支付宝/微信支付回调
		// 注意：支付回调不需要R<T>包装（@NoWrapper）
		w.Write([]byte("success"))
	}
}

// Refund 退款（不测试）
func Refund(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OrderID int64 `json:"orderId"`
			Reason  string `json:"reason"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		// TODO: 对接退款SDK
		response.OkWithData(w, r, map[string]bool{"success": true})
	}
}
