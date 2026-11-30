package model

import "time"

// Cart 购物车表
type Cart struct {
	ID         int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID     int64  `gorm:"column:user_id" json:"userId"`
	CourseID   int64  `gorm:"column:course_id" json:"courseId"`
	CoverUrl   string `gorm:"column:cover_url" json:"coverUrl"`
	CourseName string `gorm:"column:course_name" json:"courseName"`
	Price      int    `gorm:"column:price" json:"price"`
}

func (Cart) TableName() string {
	return "cart"
}

// Order 订单表
type Order struct {
	ID             int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID         int64     `gorm:"column:user_id" json:"userId"`
	Status         int       `gorm:"column:status" json:"status"`
	Message        string    `gorm:"column:message" json:"message"`
	TotalAmount    int       `gorm:"column:total_amount" json:"totalAmount"`
	RealAmount     int       `gorm:"column:real_amount" json:"realAmount"`
	DiscountAmount int       `gorm:"column:discount_amount" json:"discountAmount"`
	CreateTime     time.Time `gorm:"column:create_time" json:"createTime"`
	Deleted        int       `gorm:"column:deleted" json:"-"`
}

func (Order) TableName() string {
	return "order"
}

// OrderDetail 订单明细表
type OrderDetail struct {
	ID       int64  `gorm:"column:id;primaryKey" json:"id"`
	OrderID  int64  `gorm:"column:order_id" json:"orderId"`
	UserID   int64  `gorm:"column:user_id" json:"userId"`
	CourseID int64  `gorm:"column:course_id" json:"courseId"`
	Price    int    `gorm:"column:price" json:"price"`
	Name     string `gorm:"column:name" json:"name"`
	CoverUrl string `gorm:"column:cover_url" json:"coverUrl"`
	Status   int    `gorm:"column:status" json:"status"`
}

func (OrderDetail) TableName() string {
	return "order_detail"
}
