package handler

import (
	"net/http"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// Coupon 优惠券
type Coupon struct {
	ID          int64  `gorm:"column:id;primaryKey" json:"id"`
	Name        string `gorm:"column:name" json:"name"`
	Type        int    `gorm:"column:type" json:"type"`
	Threshold   int    `gorm:"column:threshold" json:"threshold"`
	DiscountValue int  `gorm:"column:discount_value" json:"discountValue"`
	Status      int    `gorm:"column:status" json:"status"`
}

func (Coupon) TableName() string { return "coupon" }

// UserCoupon 用户优惠券
type UserCoupon struct {
	ID       int64 `gorm:"column:id;primaryKey" json:"id"`
	UserID   int64 `gorm:"column:user_id" json:"userId"`
	CouponID int64 `gorm:"column:coupon_id" json:"couponId"`
	Status   int   `gorm:"column:status" json:"status"` // 1-未使用 2-已使用 3-已过期
}

func (UserCoupon) TableName() string { return "user_coupon" }

// FindDiscountSolution 查询可用优惠方案
func FindDiscountSolution(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: 实现优惠计算逻辑
		response.OkWithData(w, r, []interface{}{})
	}
}

// QueryDiscountDetail 查询优惠详情
func QueryDiscountDetail(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.OkWithData(w, r, map[string]interface{}{})
	}
}

// WriteOffCoupon 核销优惠券
func WriteOffCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("couponIds")
		if idsStr == "" {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Raw("UPDATE user_coupon SET status = 2 WHERE id IN (?)", idsStr)
		response.Ok(w, r)
	}
}

// RefundCoupon 退还优惠券
func RefundCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("couponIds")
		db.Raw("UPDATE user_coupon SET status = 1 WHERE id IN (?)", idsStr)
		response.Ok(w, r)
	}
}

// ListCoupons 查询优惠券列表
func ListCoupons(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var coupons []Coupon
		db.Where("status = 1").Find(&coupons)
		response.OkWithData(w, r, coupons)
	}
}

// ReceiveCoupon 领取优惠券
func ReceiveCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CouponID int64 `json:"couponId"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		userId := r.Context().Value("userId")
		uc := UserCoupon{UserID: userId.(int64), CouponID: req.CouponID, Status: 1}
		db.Create(&uc)
		response.Ok(w, r)
	}
}
