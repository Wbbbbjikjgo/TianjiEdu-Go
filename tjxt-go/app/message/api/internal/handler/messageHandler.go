package handler

import (
	"net/http"
	"strconv"

	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// MessageTemplate 短信模板
type MessageTemplate struct {
	ID                int64  `gorm:"column:id;primaryKey" json:"id"`
	Name              string `gorm:"column:name" json:"name"`
	PlatformCode      string `gorm:"column:platform_code" json:"platformCode"`
	SignName          string `gorm:"column:sign_name" json:"signName"`
	ThirdTemplateCode string `gorm:"column:third_template_code" json:"thirdTemplateCode"`
	Content           string `gorm:"column:content" json:"content"`
	Status            int    `gorm:"column:status" json:"status"`
}

func (MessageTemplate) TableName() string { return "message_template" }

// NoticeTemplate 通知模板
type NoticeTemplate struct {
	ID            int64  `gorm:"column:id;primaryKey" json:"id"`
	Name          string `gorm:"column:name" json:"name"`
	Code          string `gorm:"column:code" json:"code"`
	Type          int    `gorm:"column:type" json:"type"`
	Status        int    `gorm:"column:status" json:"status"`
	Title         string `gorm:"column:title" json:"title"`
	Content       string `gorm:"column:content" json:"content"`
	IsSmsTemplate int    `gorm:"column:is_sms_template" json:"isSmsTemplate"`
}

func (NoticeTemplate) TableName() string { return "notice_template" }

// NoticeTask 通知任务
type NoticeTask struct {
	ID         int64  `gorm:"column:id;primaryKey" json:"id"`
	TemplateID int64  `gorm:"column:template_id" json:"templateId"`
	Name       string `gorm:"column:name" json:"name"`
	Partial    int    `gorm:"column:partial" json:"partial"`
	MaxTimes   int    `gorm:"column:max_times" json:"maxTimes"`
	Interval   int    `gorm:"column:interval" json:"interval"`
	Finished   int    `gorm:"column:finished" json:"finished"`
}

func (NoticeTask) TableName() string { return "notice_task" }

// SmsPlatform 短信平台
type SmsPlatform struct {
	ID       int64  `gorm:"column:id;primaryKey" json:"id"`
	Name     string `gorm:"column:name" json:"name"`
	Code     string `gorm:"column:code" json:"code"`
	Priority int    `gorm:"column:priority" json:"priority"`
	Status   int    `gorm:"column:status" json:"status"`
}

func (SmsPlatform) TableName() string { return "sms_third_platform" }

// UserInbox 用户消息
type UserInbox struct {
	ID        int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID    int64  `gorm:"column:user_id" json:"userId"`
	Type      int    `gorm:"column:type" json:"type"`
	Title     string `gorm:"column:title" json:"title"`
	Content   string `gorm:"column:content" json:"content"`
	IsRead    int    `gorm:"column:is_read" json:"isRead"`
	Publisher int64  `gorm:"column:publisher" json:"publisher"`
}

func (UserInbox) TableName() string { return "user_inbox" }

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

// SendSms 发送短信（对接阿里云SMS，模拟发送）
func SendSms(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Phone         string `json:"phone"`
			TemplateCode  string `json:"templateCode"`
			TemplateParam string `json:"templateParam"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		// TODO: 对接阿里云SMS SDK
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
			Phone         string `json:"phone"`
			TemplateCode  string `json:"templateCode"`
			TemplateParam string `json:"templateParam"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		response.OkWithData(w, r, map[string]interface{}{"successCount": len(req), "failCount": 0})
	}
}

// ========== 短信模板 ==========

func SaveMessageTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var t MessageTemplate
		if err := httpx.Parse(r, &t); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := db.Create(&t).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": t.ID})
	}
}

func UpdateMessageTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var t MessageTemplate
		if err := httpx.Parse(r, &t); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&MessageTemplate{}).Where("id = ?", id).Updates(map[string]interface{}{
			"name": t.Name, "platform_code": t.PlatformCode, "sign_name": t.SignName,
			"third_template_code": t.ThirdTemplateCode, "content": t.Content, "status": t.Status,
		})
		response.Ok(w, r)
	}
}

func PageMessageTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		var total int64
		var list []MessageTemplate
		db.Model(&MessageTemplate{}).Count(&total)
		db.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

func DetailMessageTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var t MessageTemplate
		if err := db.Where("id = ?", id).First(&t).Error; err != nil {
			response.Fail(w, r, "模板不存在")
			return
		}
		response.OkWithData(w, r, t)
	}
}

// ========== 通知模板 ==========

func SaveNoticeTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var t NoticeTemplate
		if err := httpx.Parse(r, &t); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := db.Create(&t).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": t.ID})
	}
}

func UpdateNoticeTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var t NoticeTemplate
		if err := httpx.Parse(r, &t); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&NoticeTemplate{}).Where("id = ?", id).Updates(map[string]interface{}{
			"name": t.Name, "code": t.Code, "type": t.Type, "status": t.Status,
			"title": t.Title, "content": t.Content, "is_sms_template": t.IsSmsTemplate,
		})
		response.Ok(w, r)
	}
}

func PageNoticeTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		var total int64
		var list []NoticeTemplate
		db.Model(&NoticeTemplate{}).Count(&total)
		db.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

func DetailNoticeTemplate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var t NoticeTemplate
		if err := db.Where("id = ?", id).First(&t).Error; err != nil {
			response.Fail(w, r, "模板不存在")
			return
		}
		response.OkWithData(w, r, t)
	}
}

// ========== 通知任务 ==========

func SaveNoticeTask(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var t NoticeTask
		if err := httpx.Parse(r, &t); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := db.Create(&t).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": t.ID})
	}
}

func UpdateNoticeTask(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var t NoticeTask
		if err := httpx.Parse(r, &t); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&NoticeTask{}).Where("id = ?", id).Updates(map[string]interface{}{
			"template_id": t.TemplateID, "name": t.Name, "partial": t.Partial,
			"max_times": t.MaxTimes, "interval": t.Interval, "finished": t.Finished,
		})
		response.Ok(w, r)
	}
}

func PageNoticeTask(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		var total int64
		var list []NoticeTask
		db.Model(&NoticeTask{}).Count(&total)
		db.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

func DetailNoticeTask(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var t NoticeTask
		if err := db.Where("id = ?", id).First(&t).Error; err != nil {
			response.Fail(w, r, "任务不存在")
			return
		}
		response.OkWithData(w, r, t)
	}
}

// ========== 短信平台 ==========

func SaveSmsPlatform(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p SmsPlatform
		if err := httpx.Parse(r, &p); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := db.Create(&p).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": p.ID})
	}
}

func UpdateSmsPlatform(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var p SmsPlatform
		if err := httpx.Parse(r, &p); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&SmsPlatform{}).Where("id = ?", id).Updates(map[string]interface{}{
			"name": p.Name, "code": p.Code, "priority": p.Priority, "status": p.Status,
		})
		response.Ok(w, r)
	}
}

func PageSmsPlatform(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		var total int64
		var list []SmsPlatform
		db.Model(&SmsPlatform{}).Count(&total)
		db.Offset((page - 1) * pageSize).Limit(pageSize).Order("priority ASC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

func DetailSmsPlatform(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var p SmsPlatform
		if err := db.Where("id = ?", id).First(&p).Error; err != nil {
			response.Fail(w, r, "平台不存在")
			return
		}
		response.OkWithData(w, r, p)
	}
}

// ========== 收件箱 ==========

func SaveInbox(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserID  int64  `json:"userId"`
			Type    int    `json:"type"`
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		inbox := UserInbox{UserID: req.UserID, Type: req.Type, Title: req.Title, Content: req.Content, Publisher: currentUserId(r)}
		if err := db.Create(&inbox).Error; err != nil {
			response.Fail(w, r, "发送失败")
			return
		}
		response.Ok(w, r)
	}
}

func PageInbox(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		page, pageSize := pageParams(r)
		var total int64
		var list []UserInbox
		db.Model(&UserInbox{}).Where("user_id = ?", userId).Count(&total)
		db.Where("user_id = ?", userId).Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}
