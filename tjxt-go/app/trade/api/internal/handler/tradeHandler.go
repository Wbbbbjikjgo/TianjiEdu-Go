package handler

import (
	"net/http"
	"strconv"
	"time"

	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// Cart 购物车
type Cart struct {
	ID         int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID     int64  `gorm:"column:user_id" json:"userId"`
	CourseID   int64  `gorm:"column:course_id" json:"courseId"`
	CoverUrl   string `gorm:"column:cover_url" json:"coverUrl"`
	CourseName string `gorm:"column:course_name" json:"courseName"`
	Price      int    `gorm:"column:price" json:"price"`
}

func (Cart) TableName() string { return "cart" }

// Order 订单
type Order struct {
	ID             int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID         int64     `gorm:"column:user_id" json:"userId"`
	Status         int       `gorm:"column:status" json:"status"`
	Message        string    `gorm:"column:message" json:"message"`
	TotalAmount    int       `gorm:"column:total_amount" json:"totalAmount"`
	RealAmount     int       `gorm:"column:real_amount" json:"realAmount"`
	DiscountAmount int       `gorm:"column:discount_amount" json:"discountAmount"`
	CreateTime     time.Time `gorm:"column:create_time" json:"createTime"`
}

func (Order) TableName() string { return "order" }

// OrderDetail 订单明细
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

func (OrderDetail) TableName() string { return "order_detail" }

// RefundApply 退款申请
type RefundApply struct {
	ID            int64     `gorm:"column:id;primaryKey" json:"id"`
	OrderDetailID int64     `gorm:"column:order_detail_id" json:"orderDetailId"`
	OrderID       int64     `gorm:"column:order_id" json:"orderId"`
	UserID        int64     `gorm:"column:user_id" json:"userId"`
	RefundAmount  int       `gorm:"column:refund_amount" json:"refundAmount"`
	Status        int       `gorm:"column:status" json:"status"`
	Message       string    `gorm:"column:message" json:"message"`
	RefundReason  string    `gorm:"column:refund_reason" json:"refundReason"`
	CreateTime    time.Time `gorm:"column:create_time" json:"createTime"`
}

func (RefundApply) TableName() string { return "refund_apply" }

func currentUserId(r *http.Request) int64 {
	if id := ctxdata.GetUserId(r.Context()); id > 0 {
		return id
	}
	return 1
}

func pageParams(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("pageNo"))
	if page < 1 {
		page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	}
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if pageSize < 1 {
		pageSize = 10
	}
	return page, pageSize
}

type courseInfo struct {
	Name     string
	Price    int
	CoverUrl string
}

func loadCourse(db *gorm.DB, courseId int64) courseInfo {
	var c courseInfo
	db.Raw("SELECT name, price, cover_url FROM tj_course.course WHERE id = ? AND deleted = 0", courseId).Scan(&c)
	return c
}

// ========== 购物车 ==========

// AddToCart 加入购物车
func AddToCart(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CourseID int64 `json:"courseId"`
		}
		if err := httpx.Parse(r, &req); err != nil || req.CourseID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		userId := currentUserId(r)
		var count int64
		db.Model(&Cart{}).Where("user_id = ? AND course_id = ?", userId, req.CourseID).Count(&count)
		if count > 0 {
			response.Ok(w, r)
			return
		}
		c := loadCourse(db, req.CourseID)
		db.Create(&Cart{UserID: userId, CourseID: req.CourseID, CourseName: c.Name, Price: c.Price, CoverUrl: c.CoverUrl})
		response.Ok(w, r)
	}
}

// CartList 我的购物车
func CartList(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []Cart
		db.Where("user_id = ?", currentUserId(r)).Order("create_time DESC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// DeleteCart 删除购物车条目
func DeleteCart(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Where("id = ? AND user_id = ?", id, currentUserId(r)).Delete(&Cart{})
		response.Ok(w, r)
	}
}

// ClearCart 清空购物车
func ClearCart(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		db.Where("user_id = ?", currentUserId(r)).Delete(&Cart{})
		response.Ok(w, r)
	}
}

// ========== 订单 ==========

// PrePlaceOrder 预下单
func PrePlaceOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("courseIds")
		if idsStr == "" {
			response.Fail(w, r, "请选择课程")
			return
		}
		type CourseInfo struct {
			ID       int64  `gorm:"column:id" json:"id"`
			Name     string `gorm:"column:name" json:"name"`
			Price    int    `gorm:"column:price" json:"price"`
			CoverUrl string `gorm:"column:cover_url" json:"coverUrl"`
		}
		var courses []CourseInfo
		db.Raw("SELECT id, name, price, cover_url FROM tj_course.course WHERE id IN (?) AND deleted = 0 AND status = 2", idsStr).Scan(&courses)

		total := 0
		list := make([]map[string]interface{}, 0, len(courses))
		for _, c := range courses {
			total += c.Price
			list = append(list, map[string]interface{}{"courseId": c.ID, "name": c.Name, "price": c.Price, "coverUrl": c.CoverUrl})
		}
		response.OkWithData(w, r, map[string]interface{}{"courses": list, "totalPrice": total, "actualPrice": total})
	}
}

// PlaceOrder 下单
func PlaceOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CourseIds []int64 `json:"courseIds"`
		}
		if err := httpx.Parse(r, &req); err != nil || len(req.CourseIds) == 0 {
			response.Fail(w, r, "请选择课程")
			return
		}
		userId := currentUserId(r)
		now := time.Now()
		orderId := now.UnixNano() / 1e6
		total := 0
		details := make([]OrderDetail, 0, len(req.CourseIds))
		seq := int64(1)
		for _, cid := range req.CourseIds {
			c := loadCourse(db, cid)
			total += c.Price
			details = append(details, OrderDetail{
				ID: orderId + seq, OrderID: orderId, UserID: userId, CourseID: cid,
				Price: c.Price, Name: c.Name, CoverUrl: c.CoverUrl, Status: 1,
			})
			seq++
		}
		order := Order{ID: orderId, UserID: userId, Status: 1, TotalAmount: total, RealAmount: total, CreateTime: now}
		if err := db.Create(&order).Error; err != nil {
			response.Fail(w, r, "下单失败")
			return
		}
		for _, d := range details {
			db.Create(&d)
		}
		response.OkWithData(w, r, map[string]interface{}{"orderId": orderId, "totalAmount": total, "actualAmount": total})
	}
}

// FreeCourseEnroll 免费课程报名
func FreeCourseEnroll(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["courseId"], 10, 64)
		userId := currentUserId(r)
		now := time.Now()
		orderId := now.UnixNano() / 1e6
		c := loadCourse(db, courseId)
		db.Create(&Order{ID: orderId, UserID: userId, Status: 5, TotalAmount: 0, RealAmount: 0, CreateTime: now})
		db.Create(&OrderDetail{ID: orderId + 1, OrderID: orderId, UserID: userId, CourseID: courseId, Price: 0, Name: c.Name, CoverUrl: c.CoverUrl, Status: 5})
		response.OkWithData(w, r, map[string]int64{"orderId": orderId})
	}
}

// OrderPage 订单分页
func OrderPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		query := db.Model(&Order{}).Where("user_id = ? AND deleted = 0", currentUserId(r))
		if status := r.URL.Query().Get("status"); status != "" {
			query = query.Where("status = ?", status)
		}
		var total int64
		query.Count(&total)
		var list []Order
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// OrderDetailById 订单详情
func OrderDetailById(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var order Order
		if err := db.Where("id = ? AND user_id = ? AND deleted = 0", id, currentUserId(r)).First(&order).Error; err != nil {
			response.Fail(w, r, "订单不存在")
			return
		}
		var details []OrderDetail
		db.Where("order_id = ?", id).Find(&details)
		response.OkWithData(w, r, map[string]interface{}{"order": order, "details": details})
	}
}

// OrderStatus 订单状态
func OrderStatus(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var order Order
		if err := db.Where("id = ? AND user_id = ?", id, currentUserId(r)).First(&order).Error; err != nil {
			response.Fail(w, r, "订单不存在")
			return
		}
		response.OkWithData(w, r, map[string]int{"status": order.Status})
	}
}

// CancelOrder 取消订单
func CancelOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Model(&Order{}).Where("id = ? AND user_id = ?", id, currentUserId(r)).Updates(map[string]interface{}{"status": 3})
		response.Ok(w, r)
	}
}

// DeleteOrder 删除订单（逻辑删除）
func DeleteOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Model(&Order{}).Where("id = ? AND user_id = ?", id, currentUserId(r)).Update("deleted", 1)
		response.Ok(w, r)
	}
}

// ========== 订单明细 ==========

// OrderDetailPage 订单明细分页
func OrderDetailPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		query := db.Model(&OrderDetail{}).Where("user_id = ?", currentUserId(r))
		if orderId := r.URL.Query().Get("orderId"); orderId != "" {
			query = query.Where("order_id = ?", orderId)
		}
		var total int64
		query.Count(&total)
		var list []OrderDetail
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// OrderDetailInfo 订单明细详情
func OrderDetailInfo(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var d OrderDetail
		if err := db.Where("id = ? AND user_id = ?", id, currentUserId(r)).First(&d).Error; err != nil {
			response.Fail(w, r, "订单明细不存在")
			return
		}
		response.OkWithData(w, r, d)
	}
}

// CountEnrollNum 统计课程报名人数
func CountEnrollNum(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("courseIdList")
		type Result struct {
			CourseID int64 `gorm:"column:course_id"`
			Num      int   `gorm:"column:num"`
		}
		var results []Result
		db.Raw("SELECT course_id, COUNT(*) as num FROM order_detail WHERE course_id IN (?) GROUP BY course_id", idsStr).Scan(&results)
		m := make(map[int64]int, len(results))
		for _, res := range results {
			m[res.CourseID] = res.Num
		}
		response.OkWithData(w, r, m)
	}
}

// CountEnrollCourse 统计学生报名课程数
func CountEnrollCourse(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("studentIds")
		type Result struct {
			UserID int64 `gorm:"column:user_id"`
			Num    int   `gorm:"column:num"`
		}
		var results []Result
		db.Raw("SELECT o.user_id, COUNT(DISTINCT od.course_id) AS num FROM order_detail od JOIN `order` o ON o.id = od.order_id WHERE o.status IN (2,4,5) AND o.user_id IN (?) GROUP BY o.user_id", idsStr).Scan(&results)
		m := make(map[int64]int, len(results))
		for _, res := range results {
			m[res.UserID] = res.Num
		}
		response.OkWithData(w, r, m)
	}
}

// PurchaseInfo 课程购买信息
func PurchaseInfo(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(r.URL.Query().Get("courseId"), 10, 64)
		var total int64
		db.Raw("SELECT COUNT(*) FROM order_detail od JOIN `order` o ON o.id = od.order_id WHERE od.course_id = ? AND o.status IN (2,4,5)", courseId).Scan(&total)
		response.OkWithData(w, r, map[string]interface{}{
			"courseId": courseId, "totalBought": total, "hasBought": total > 0,
		})
	}
}

// CheckMyLesson 检查当前用户是否已购买课程
func CheckMyLesson(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		userId := currentUserId(r)
		var count int64
		db.Raw("SELECT COUNT(*) FROM order_detail od JOIN `order` o ON od.order_id = o.id WHERE od.course_id = ? AND o.user_id = ? AND o.status IN (2,4,5)", courseId, userId).Scan(&count)
		response.OkWithData(w, r, count > 0)
	}
}

// ========== 退款申请 ==========

// RefundApplyCreate 申请退款
func RefundApplyCreate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OrderDetailID int64  `json:"orderDetailId"`
			RefundReason  string `json:"refundReason"`
		}
		if err := httpx.Parse(r, &req); err != nil || req.OrderDetailID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		var detail OrderDetail
		if err := db.Where("id = ? AND user_id = ?", req.OrderDetailID, currentUserId(r)).First(&detail).Error; err != nil {
			response.Fail(w, r, "订单明细不存在")
			return
		}
		now := time.Now()
		apply := RefundApply{
			ID: now.UnixNano() / 1e6, OrderDetailID: detail.ID, OrderID: detail.OrderID,
			UserID: currentUserId(r), RefundAmount: detail.Price, Status: 1,
			RefundReason: req.RefundReason, CreateTime: now,
		}
		db.Create(&apply)
		db.Model(&OrderDetail{}).Where("id = ?", detail.ID).Update("refund_status", 1)
		response.Ok(w, r)
	}
}

// RefundApplyApproval 审批退款
func RefundApplyApproval(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID    int64 `json:"id"`
			Agree bool  `json:"agree"`
		}
		if err := httpx.Parse(r, &req); err != nil || req.ID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		status := 4 // 拒绝
		if req.Agree {
			status = 3 // 同意
		}
		db.Model(&RefundApply{}).Where("id = ?", req.ID).Update("status", status)
		response.Ok(w, r)
	}
}

// RefundApplyCancel 取消退款
func RefundApplyCancel(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `json:"id"`
		}
		if err := httpx.Parse(r, &req); err != nil || req.ID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&RefundApply{}).Where("id = ? AND user_id = ?", req.ID, currentUserId(r)).Update("status", 2)
		response.Ok(w, r)
	}
}

// RefundApplyPage 退款申请分页
func RefundApplyPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		var total int64
		db.Model(&RefundApply{}).Count(&total)
		var list []RefundApply
		db.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// RefundApplyDetail 退款详情
func RefundApplyDetail(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var apply RefundApply
		if err := db.Where("id = ?", id).First(&apply).Error; err != nil {
			response.Fail(w, r, "退款申请不存在")
			return
		}
		response.OkWithData(w, r, apply)
	}
}

// RefundApplyNext 待审批的下一条
func RefundApplyNext(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var apply RefundApply
		if err := db.Where("status = 1").Order("create_time ASC").First(&apply).Error; err != nil {
			response.OkWithData(w, r, nil)
			return
		}
		response.OkWithData(w, r, apply)
	}
}

// ========== 支付 ==========

// PayOrder 发起支付（模拟）
func PayOrder(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OrderID    int64  `json:"orderId"`
			PayType    int    `json:"payType"`
			PayChannel string `json:"payChannel"`
		}
		httpx.Parse(r, &req)
		payOrderNo := time.Now().UnixNano()
		db.Model(&Order{}).Where("id = ?", req.OrderID).Updates(map[string]interface{}{
			"pay_order_no": payOrderNo, "pay_channel": req.PayChannel,
		})
		response.OkWithData(w, r, map[string]interface{}{
			"payOrderNo": payOrderNo,
			"payUrl":     "https://pay.example.com/" + strconv.FormatInt(payOrderNo, 10),
		})
	}
}

// PayChannels 支付渠道列表
func PayChannels(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type Channel struct {
			ID          int64  `gorm:"column:id" json:"id"`
			Name        string `gorm:"column:name" json:"name"`
			ChannelCode string `gorm:"column:channel_code" json:"channelCode"`
			ChannelIcon string `gorm:"column:channel_icon" json:"channelIcon"`
			Status      int    `gorm:"column:status" json:"status"`
		}
		var list []Channel
		db.Raw("SELECT id, name, channel_code, channel_icon, status FROM tj_pay.pay_channel WHERE status = 1 ORDER BY channel_priority ASC").Scan(&list)
		response.OkWithData(w, r, list)
	}
}
