package handler

import (
	"net/http"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// SendSms 发送短信通知（阿里云SMS，代码正常写，不测试）
func SendSms(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Phone        string `json:"phone"`
			TemplateCode string `json:"templateCode"`
			TemplateParam string `json:"templateParam"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		// TODO: 对接阿里云SMS SDK发送短信
		// 当前不测试，仅保留接口
		response.OkWithData(w, r, map[string]interface{}{
			"success": true,
			"message": "短信发送成功（模拟）",
		})
	}
}

// SendSmsBatch 批量发送短信
func SendSmsBatch(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req []struct {
			Phone        string `json:"phone"`
			TemplateCode string `json:"templateCode"`
			TemplateParam string `json:"templateParam"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		// TODO: 批量发送
		response.OkWithData(w, r, map[string]interface{}{
			"successCount": len(req),
			"failCount":    0,
		})
	}
}
