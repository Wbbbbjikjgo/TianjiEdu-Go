package model

// Coupon 优惠券规则表
type Coupon struct {
	ID                int64  `gorm:"column:id;primaryKey" json:"id"`
	Name              string `gorm:"column:name" json:"name"`
	Type              int    `gorm:"column:type" json:"type"`
	DiscountType      int    `gorm:"column:discount_type" json:"discountType"`
	DiscountValue     int    `gorm:"column:discount_value" json:"discountValue"`
	ThresholdAmount   int    `gorm:"column:threshold_amount" json:"thresholdAmount"`
	MaxDiscountAmount int    `gorm:"column:max_discount_amount" json:"maxDiscountAmount"`
	Status            int    `gorm:"column:status" json:"status"`
}

func (Coupon) TableName() string {
	return "coupon"
}

// UserCoupon 用户优惠券记录表
type UserCoupon struct {
	ID       int64 `gorm:"column:id;primaryKey" json:"id"`
	UserID   int64 `gorm:"column:user_id" json:"userId"`
	CouponID int64 `gorm:"column:coupon_id" json:"couponId"`
	Status   int   `gorm:"column:status" json:"status"`
}

func (UserCoupon) TableName() string {
	return "user_coupon"
}
