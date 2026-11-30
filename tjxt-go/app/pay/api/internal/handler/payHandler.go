package handler

import (
	"net/http"
	"strconv"
	"time"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// PayChannel 支付渠道
type PayChannel struct {
	ID              int64  `gorm:"column:id;primaryKey" json:"id"`
	Name            string `gorm:"column:name" json:"name"`
	ChannelCode     string `gorm:"column:channel_code" json:"channelCode"`
	ChannelPriority int    `gorm:"column:channel_priority" json:"channelPriority"`
	ChannelIcon     string `gorm:"column:channel_icon" json:"channelIcon"`
	Status          int    `gorm:"column:status" json:"status"`
}

func (PayChannel) TableName() string { return "pay_channel" }

// PayOrder 支付订单
type PayOrder struct {
	ID             int64  `gorm:"column:id;primaryKey" json:"id"`
	BizOrderNo     int64  `gorm:"column:biz_order_no" json:"bizOrderNo"`
	PayOrderNo     int64  `gorm:"column:pay_order_no" json:"payOrderNo"`
	BizUserID      int64  `gorm:"column:biz_user_id" json:"bizUserId"`
	PayChannelCode string `gorm:"column:pay_channel_code" json:"payChannelCode"`
	Amount         int    `gorm:"column:amount" json:"amount"`
	PayType        int    `gorm:"column:pay_type" json:"payType"`
	Status         int    `gorm:"column:status" json:"status"`
	QrCodeUrl      string `gorm:"column:qr_code_url" json:"qrCodeUrl"`
}

func (PayOrder) TableName() string { return "pay_order" }

// RefundOrder 退款订单
type RefundOrder struct {
	ID               int64  `gorm:"column:id;primaryKey" json:"id"`
	BizOrderNo       int64  `gorm:"column:biz_order_no" json:"bizOrderNo"`
	BizRefundOrderNo int64  `gorm:"column:biz_refund_order_no" json:"bizRefundOrderNo"`
	PayOrderNo       int64  `gorm:"column:pay_order_no" json:"payOrderNo"`
	RefundOrderNo    int64  `gorm:"column:refund_order_no" json:"refundOrderNo"`
	RefundAmount     int    `gorm:"column:refund_amount" json:"refundAmount"`
	TotalAmount      int    `gorm:"column:total_amount" json:"totalAmount"`
	PayChannelCode   string `gorm:"column:pay_channel_code" json:"payChannelCode"`
	Status           int    `gorm:"column:status" json:"status"`
}

func (RefundOrder) TableName() string { return "refund_order" }

// ========== 支付渠道 ==========

// PayChannelList 支付渠道列表
func PayChannelList(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []PayChannel
		db.Where("status = 1").Order("channel_priority ASC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// SavePayChannel 新增支付渠道
func SavePayChannel(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c PayChannel
		if err := httpx.Parse(r, &c); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if c.Status == 0 {
			c.Status = 1
		}
		if err := db.Create(&c).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": c.ID})
	}
}

// UpdatePayChannel 修改支付渠道
func UpdatePayChannel(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var c PayChannel
		if err := httpx.Parse(r, &c); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&PayChannel{}).Where("id = ?", id).Updates(map[string]interface{}{
			"name": c.Name, "channel_code": c.ChannelCode,
			"channel_priority": c.ChannelPriority, "channel_icon": c.ChannelIcon, "status": c.Status,
		})
		response.Ok(w, r)
	}
}

// ========== 支付订单 ==========

// CreatePayOrder 创建支付订单（支付宝/微信，返回支付链接，模拟）
func CreatePayOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			BizOrderNo     int64  `json:"bizOrderNo"`
			BizUserID      int64  `json:"bizUserId"`
			PayChannelCode string `json:"payChannelCode"`
			Amount         int    `json:"amount"`
			PayType        int    `json:"payType"`
			NotifyUrl      string `json:"notifyUrl"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if req.BizOrderNo == 0 {
			response.Fail(w, r, "业务订单号不能为空")
			return
		}

		payOrder := PayOrder{
			ID:             time.Now().UnixNano() / 1e6,
			BizOrderNo:     req.BizOrderNo,
			PayOrderNo:     time.Now().UnixNano(),
			BizUserID:      req.BizUserID,
			PayChannelCode: req.PayChannelCode,
			Amount:         req.Amount,
			PayType:        req.PayType,
			Status:         1,
			QrCodeUrl:      "https://pay.example.com/qr/" + strconv.FormatInt(req.BizOrderNo, 10),
		}
		if err := db.Create(&payOrder).Error; err != nil {
			response.Fail(w, r, "创建支付单失败")
			return
		}
		response.OkWithData(w, r, map[string]interface{}{
			"payOrderNo": payOrder.PayOrderNo,
			"qrCodeUrl":  payOrder.QrCodeUrl,
			"status":     payOrder.Status,
		})
	}
}

// PayOrderStatus 查询支付状态
func PayOrderStatus(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizOrderNo, _ := strconv.ParseInt(pathvar.Vars(r)["bizOrderId"], 10, 64)
		var order PayOrder
		if err := db.Where("biz_order_no = ?", bizOrderNo).Order("id DESC").First(&order).Error; err != nil {
			response.OkWithData(w, r, map[string]int{"status": 0})
			return
		}
		response.OkWithData(w, r, map[string]interface{}{"status": order.Status, "payOrderNo": order.PayOrderNo})
	}
}

// ========== 退款 ==========

// CreateRefundOrder 创建退款单（模拟）
func CreateRefundOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			BizOrderNo       int64  `json:"bizOrderNo"`
			BizRefundOrderNo int64  `json:"bizRefundOrderNo"`
			PayOrderNo       int64  `json:"payOrderNo"`
			RefundAmount     int    `json:"refundAmount"`
			TotalAmount      int    `json:"totalAmount"`
			PayChannelCode   string `json:"payChannelCode"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		refund := RefundOrder{
			ID:               time.Now().UnixNano() / 1e6,
			BizOrderNo:       req.BizOrderNo,
			BizRefundOrderNo: req.BizRefundOrderNo,
			PayOrderNo:       req.PayOrderNo,
			RefundOrderNo:    time.Now().UnixNano(),
			RefundAmount:     req.RefundAmount,
			TotalAmount:      req.TotalAmount,
			PayChannelCode:   req.PayChannelCode,
			Status:           1,
		}
		if err := db.Create(&refund).Error; err != nil {
			response.Fail(w, r, "创建退款单失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"refundOrderNo": refund.RefundOrderNo})
	}
}

// RefundOrderStatus 查询退款状态
func RefundOrderStatus(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizRefundOrderNo, _ := strconv.ParseInt(pathvar.Vars(r)["bizRefundOrderId"], 10, 64)
		var refund RefundOrder
		if err := db.Where("biz_refund_order_no = ?", bizRefundOrderNo).Order("id DESC").First(&refund).Error; err != nil {
			response.OkWithData(w, r, map[string]int{"status": 0})
			return
		}
		response.OkWithData(w, r, map[string]interface{}{"status": refund.Status, "refundOrderNo": refund.RefundOrderNo})
	}
}

// ========== 回调 ==========

// Notify 支付/退款回调（直接返回 success）
func Notify(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("success"))
	}
}
