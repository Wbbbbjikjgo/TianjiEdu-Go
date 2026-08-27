package handler

import (
	"net/http"
	"strconv"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// Cart 购物车模型
type Cart struct {
	ID       int64 `gorm:"column:id;primaryKey" json:"id"`
	UserID   int64 `gorm:"column:user_id" json:"userId"`
	CourseID int64 `gorm:"column:course_id" json:"courseId"`
}

func (Cart) TableName() string { return "cart" }

// Order 订单模型
type Order struct {
	ID          int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID      int64  `gorm:"column:user_id" json:"userId"`
	TotalPrice  int    `gorm:"column:total_price" json:"totalPrice"`
	ActualPrice int    `gorm:"column:actual_price" json:"actualPrice"`
	Status      int    `gorm:"column:status" json:"status"`
	PayType     int    `gorm:"column:pay_type" json:"payType"`
	PayOrderNo  string `gorm:"column:pay_order_no" json:"payOrderNo"`
}

func (Order) TableName() string { return "order" }

// OrderDetail 订单详情
type OrderDetail struct {
	ID       int64 `gorm:"column:id;primaryKey" json:"id"`
	OrderID  int64 `gorm:"column:order_id" json:"orderId"`
	CourseID int64 `gorm:"column:course_id" json:"courseId"`
	Price    int   `gorm:"column:price" json:"price"`
}

func (OrderDetail) TableName() string { return "order_detail" }

// AddToCart 添加课程到购物车
func AddToCart(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CourseID int64 `json:"courseId"`
			UserID   int64 `json:"userId"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		// 检查是否已在购物车
		var count int64
		db.Model(&Cart{}).Where("user_id = ? AND course_id = ?", req.UserID, req.CourseID).Count(&count)
		if count > 0 {
			response.Fail(w, r, "课程已在购物车中")
			return
		}
		cart := Cart{UserID: req.UserID, CourseID: req.CourseID}
		db.Create(&cart)
		response.Ok(w, r)
	}
}

// PrePlaceOrder 预下单
func PrePlaceOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("courseIds")
		if idsStr == "" {
			response.Fail(w, r, "请选择课程")
			return
		}
		// 查询课程信息
		type CourseInfo struct {
			ID    int64  `json:"id"`
			Name  string `json:"name"`
			Price int    `json:"price"`
		}
		var courses []CourseInfo
		db.Raw("SELECT id, name, price FROM course WHERE id IN (?) AND deleted = 0 AND status = 2", idsStr).Scan(&courses)

		totalPrice := 0
		var courseList []map[string]interface{}
		for _, c := range courses {
			totalPrice += c.Price
			courseList = append(courseList, map[string]interface{}{
				"courseId": c.ID, "name": c.Name, "price": c.Price,
			})
		}

		response.OkWithData(w, r, map[string]interface{}{
			"courses":     courseList,
			"totalPrice":  totalPrice,
			"actualPrice": totalPrice,
		})
	}
}

// CountEnrollNum 统计课程报名人数
func CountEnrollNum(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("courseIdList")
		type Result struct {
			CourseID int64 `json:"courseId"`
			Num      int   `json:"num"`
		}
		var results []Result
		db.Raw("SELECT course_id, COUNT(*) as num FROM order_detail WHERE course_id IN (?) GROUP BY course_id", idsStr).Scan(&results)
		m := make(map[int64]int)
		for _, r := range results {
			m[r.CourseID] = r.Num
		}
		response.OkWithData(w, r, m)
	}
}

// CheckMyLesson 检查是否已购买课程
func CheckMyLesson(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		courseId, _ := strconv.ParseInt(idStr, 10, 64)
		userId := r.Context().Value("userId")

		var count int64
		db.Raw("SELECT COUNT(*) FROM order_detail od JOIN `order` o ON od.order_id = o.id WHERE od.course_id = ? AND o.user_id = ? AND o.status = 2", courseId, userId).Scan(&count)
		response.OkWithData(w, r, count > 0)
	}
}
