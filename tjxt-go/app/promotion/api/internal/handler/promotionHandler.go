package handler

import (
	"net/http"
	"strconv"
	"time"

	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"
	pbCourse "tjxt/rpc/course"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// Deps 促销 API 依赖（DB + 其它模块 RPC）
type Deps struct {
	DB        *gorm.DB
	CourseRpc pbCourse.CourseServiceClient
}

// Coupon 优惠券规则表
type Coupon struct {
	ID                int64     `gorm:"column:id;primaryKey" json:"id"`
	Name              string    `gorm:"column:name" json:"name"`
	Type              int       `gorm:"column:type" json:"type"`
	DiscountType      int       `gorm:"column:discount_type" json:"discountType"`
	Specific          int       `gorm:"column:specific" json:"specific"`
	DiscountValue     int       `gorm:"column:discount_value" json:"discountValue"`
	ThresholdAmount   int       `gorm:"column:threshold_amount" json:"thresholdAmount"`
	MaxDiscountAmount int       `gorm:"column:max_discount_amount" json:"maxDiscountAmount"`
	ObtainWay         int       `gorm:"column:obtain_way" json:"obtainWay"`
	Status            int       `gorm:"column:status" json:"status"`
	TotalNum          int       `gorm:"column:total_num" json:"totalNum"`
	IssueNum          int       `gorm:"column:issue_num" json:"issueNum"`
	UsedNum           int       `gorm:"column:used_num" json:"usedNum"`
	UserLimit         int       `gorm:"column:user_limit" json:"userLimit"`
	CreateTime        time.Time `gorm:"column:create_time" json:"createTime"`
	ScopeNames        []string  `gorm:"-" json:"scopeNames,omitempty"` // 作用范围课程名（Course RPC）
}

func (Coupon) TableName() string { return "coupon" }

// UserCoupon 用户优惠券记录表
type UserCoupon struct {
	ID            int64      `gorm:"column:id;primaryKey" json:"id"`
	UserID        int64      `gorm:"column:user_id" json:"userId"`
	CouponID      int64      `gorm:"column:coupon_id" json:"couponId"`
	TermBeginTime *time.Time `gorm:"column:term_begin_time" json:"termBeginTime"`
	TermEndTime   *time.Time `gorm:"column:term_end_time" json:"termEndTime"`
	UsedTime      *time.Time `gorm:"column:used_time" json:"usedTime"`
	Status        int        `gorm:"column:status" json:"status"`
	CreateTime    time.Time  `gorm:"column:create_time" json:"createTime"`
}

func (UserCoupon) TableName() string { return "user_coupon" }

// ExchangeCode 兑换码表
type ExchangeCode struct {
	ID               int64      `gorm:"column:id;primaryKey" json:"id"`
	Code             string     `gorm:"column:code" json:"code"`
	Status           int        `gorm:"column:status" json:"status"`
	UserID           *int64     `gorm:"column:user_id" json:"userId"`
	Type             int        `gorm:"column:type" json:"type"`
	ExchangeTargetID *int64     `gorm:"column:exchange_target_id" json:"exchangeTargetId"`
	CreateTime       time.Time  `gorm:"column:create_time" json:"createTime"`
	ExpiredTime      *time.Time `gorm:"column:expired_time" json:"expiredTime"`
}

func (ExchangeCode) TableName() string { return "exchange_code" }

func currentUserId(r *http.Request) int64 {
	if id := ctxdata.GetUserId(r.Context()); id > 0 {
		return id
	}
	return 1
}

// ========== 优惠券管理 ==========

// CreateCoupon 新增优惠券
func CreateCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c Coupon
		if err := httpx.Parse(r, &c); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if c.Name == "" {
			response.Fail(w, r, "优惠券名称不能为空")
			return
		}
		if c.Status == 0 {
			c.Status = 1
		}
		if c.UserLimit == 0 {
			c.UserLimit = 1
		}
		if err := db.Create(&c).Error; err != nil {
			response.Fail(w, r, "新增失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": c.ID})
	}
}

// CouponPage 优惠券分页
func CouponPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		var total int64
		var list []Coupon
		db.Model(&Coupon{}).Count(&total)
		db.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// CouponDetail 优惠券详情，并补充作用范围课程名（Course RPC getSimpleInfoList）
func CouponDetail(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var c Coupon
		if err := deps.DB.Where("id = ?", id).First(&c).Error; err != nil {
			response.Fail(w, r, "优惠券不存在")
			return
		}

		c.ScopeNames = deps.scopeCourseNames(r, c.ID)
		response.OkWithData(w, r, c)
	}
}

// scopeCourseNames 查询优惠券作用范围中的课程名
func (d *Deps) scopeCourseNames(r *http.Request, couponId int64) []string {
	// coupon_scope.type: 1-分类, 2-课程
	type scopeRow struct {
		BizID int64 `gorm:"column:biz_id"`
	}
	var scopes []scopeRow
	d.DB.Table("coupon_scope").Select("biz_id").Where("coupon_id = ? AND type = 2", couponId).Find(&scopes)
	if len(scopes) == 0 || d.CourseRpc == nil {
		return nil
	}

	ids := make([]int64, 0, len(scopes))
	for _, s := range scopes {
		ids = append(ids, s.BizID)
	}
	resp, err := d.CourseRpc.GetSimpleInfoList(r.Context(), &pbCourse.CourseIdsReq{Ids: ids})
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(resp.Items))
	for _, item := range resp.Items {
		names = append(names, item.Name)
	}
	return names
}

// ListCoupons 可领取的优惠券列表
func ListCoupons(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []Coupon
		db.Where("status IN (2, 3)").Order("create_time DESC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// IssueCoupon 发放优惠券（开始）
func IssueCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		if err := db.Model(&Coupon{}).Where("id = ?", id).Update("status", 3).Error; err != nil {
			response.Fail(w, r, "操作失败")
			return
		}
		response.Ok(w, r)
	}
}

// PauseCoupon 暂停优惠券
func PauseCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		if err := db.Model(&Coupon{}).Where("id = ?", id).Update("status", 5).Error; err != nil {
			response.Fail(w, r, "操作失败")
			return
		}
		response.Ok(w, r)
	}
}

// DeleteCoupon 删除优惠券
func DeleteCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Where("id = ?", id).Delete(&Coupon{})
		response.Ok(w, r)
	}
}

// ========== 用户优惠券 ==========

// ReceiveCoupon 领取优惠券
func ReceiveCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		couponId, _ := strconv.ParseInt(pathvar.Vars(r)["couponId"], 10, 64)
		userId := currentUserId(r)

		var coupon Coupon
		if err := db.Where("id = ?", couponId).First(&coupon).Error; err != nil {
			response.Fail(w, r, "优惠券不存在")
			return
		}

		var received int64
		db.Model(&UserCoupon{}).Where("user_id = ? AND coupon_id = ?", userId, couponId).Count(&received)
		if coupon.UserLimit > 0 && received >= int64(coupon.UserLimit) {
			response.Fail(w, r, "已达到领取上限")
			return
		}

		now := time.Now()
		uc := UserCoupon{UserID: userId, CouponID: couponId, Status: 1, CreateTime: now}
		if err := db.Create(&uc).Error; err != nil {
			response.Fail(w, r, "领取失败")
			return
		}
		db.Model(&Coupon{}).Where("id = ?", couponId).UpdateColumn("issue_num", gorm.Expr("issue_num + 1"))
		response.Ok(w, r)
	}
}

// ExchangeCoupon 兑换码兑换
func ExchangeCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := pathvar.Vars(r)["code"]
		userId := currentUserId(r)

		var ec ExchangeCode
		if err := db.Where("code = ? AND status = 1", code).First(&ec).Error; err != nil {
			response.Fail(w, r, "兑换码无效")
			return
		}
		if ec.ExpiredTime != nil && ec.ExpiredTime.Before(time.Now()) {
			response.Fail(w, r, "兑换码已过期")
			return
		}
		if ec.ExchangeTargetID == nil {
			response.Fail(w, r, "兑换码无对应优惠券")
			return
		}

		now := time.Now()
		uc := UserCoupon{UserID: userId, CouponID: *ec.ExchangeTargetID, Status: 1, CreateTime: now}
		if err := db.Create(&uc).Error; err != nil {
			response.Fail(w, r, "兑换失败")
			return
		}
		db.Model(&ExchangeCode{}).Where("id = ?", ec.ID).Updates(map[string]interface{}{"status": 2, "user_id": userId})
		response.Ok(w, r)
	}
}

// UserCouponPage 我的优惠券分页
func UserCouponPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		page, _ := strconv.Atoi(r.URL.Query().Get("pageNo"))
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		if pageSize < 1 {
			pageSize = 10
		}
		statusStr := r.URL.Query().Get("status")

		query := db.Model(&UserCoupon{}).Where("user_id = ?", userId)
		if statusStr != "" {
			if st, err := strconv.Atoi(statusStr); err == nil {
				query = query.Where("status = ?", st)
			}
		}

		var total int64
		query.Count(&total)
		var list []UserCoupon
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// AvailableCoupons 查询可用优惠券
func AvailableCoupons(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		var list []UserCoupon
		db.Where("user_id = ? AND status = 1", userId).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// DiscountCoupon 计算优惠（简化：按订单金额计算最优优惠）
func DiscountCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			TotalAmount int     `json:"totalAmount"`
			CouponIds   []int64 `json:"couponIds"`
		}
		httpx.Parse(r, &req)
		userId := currentUserId(r)

		query := db.Where("user_id = ? AND status = 1", userId)
		if len(req.CouponIds) > 0 {
			query = query.Where("id IN ?", req.CouponIds)
		}
		var ucs []UserCoupon
		query.Find(&ucs)

		discount := 0
		for _, uc := range ucs {
			var c Coupon
			if err := db.Where("id = ?", uc.CouponID).First(&c).Error; err != nil {
				continue
			}
			if d := calcDiscount(&c, req.TotalAmount); d > discount {
				discount = d
			}
		}
		response.OkWithData(w, r, map[string]int{"discountAmount": discount})
	}
}

// UseCoupon 核销优惠券
func UseCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CouponIds []int64 `json:"couponIds"`
		}
		if err := httpx.Parse(r, &req); err != nil || len(req.CouponIds) == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		now := time.Now()
		db.Model(&UserCoupon{}).Where("id IN ?", req.CouponIds).Updates(map[string]interface{}{"status": 2, "used_time": now})
		response.Ok(w, r)
	}
}

// RefundCoupon 退还优惠券
func RefundCoupon(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CouponIds []int64 `json:"couponIds"`
		}
		if err := httpx.Parse(r, &req); err != nil || len(req.CouponIds) == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&UserCoupon{}).Where("id IN ?", req.CouponIds).Updates(map[string]interface{}{"status": 1, "used_time": nil})
		response.Ok(w, r)
	}
}

// CouponRules 查询优惠规则
func CouponRules(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []Coupon
		db.Where("status IN (2, 3)").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// ExchangeCodePage 兑换码分页
func ExchangeCodePage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("pageNo"))
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		if pageSize < 1 {
			pageSize = 10
		}
		var total int64
		var list []ExchangeCode
		db.Model(&ExchangeCode{}).Count(&total)
		db.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// calcDiscount 根据优惠券规则计算优惠金额
func calcDiscount(c *Coupon, total int) int {
	if c.ThresholdAmount > 0 && total < c.ThresholdAmount {
		return 0
	}
	var discount int
	switch c.DiscountType {
	case 1:
		discount = c.DiscountValue
	case 2:
		if c.ThresholdAmount > 0 {
			discount = (total / c.ThresholdAmount) * c.DiscountValue
		}
	case 3:
		if c.DiscountValue > 0 && c.DiscountValue < 100 {
			discount = total * (100 - c.DiscountValue) / 100
		}
	case 4:
		discount = c.DiscountValue
	}
	if discount > total {
		discount = total
	}
	if c.MaxDiscountAmount > 0 && discount > c.MaxDiscountAmount {
		discount = c.MaxDiscountAmount
	}
	if discount < 0 {
		discount = 0
	}
	return discount
}
