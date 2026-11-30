package handler

import (
	"net/http"
	"strconv"
	"strings"

	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// LikedRecord 点赞记录
type LikedRecord struct {
	ID      int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID  int64  `gorm:"column:user_id" json:"userId"`
	BizID   int64  `gorm:"column:biz_id" json:"bizId"`
	BizType string `gorm:"column:biz_type" json:"bizType"`
}

func (LikedRecord) TableName() string { return "liked_record" }

// currentUserId 获取当前用户ID（本地联调默认使用1号用户）
func currentUserId(r *http.Request) int64 {
	if id := ctxdata.GetUserId(r.Context()); id > 0 {
		return id
	}
	return 1
}

func parseIds(s string) []int64 {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if id, err := strconv.ParseInt(p, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// LikeBiz 点赞
func LikeBiz(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			BizID   int64  `json:"bizId"`
			BizType string `json:"bizType"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if req.BizID == 0 {
			response.Fail(w, r, "业务ID不能为空")
			return
		}

		userId := currentUserId(r)
		var count int64
		db.Model(&LikedRecord{}).Where("user_id = ? AND biz_id = ?", userId, req.BizID).Count(&count)
		if count == 0 {
			db.Create(&LikedRecord{UserID: userId, BizID: req.BizID, BizType: req.BizType})
		}
		response.Ok(w, r)
	}
}

// CancelLike 取消点赞
func CancelLike(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizIdStr := r.URL.Query().Get("bizId")
		bizId, _ := strconv.ParseInt(bizIdStr, 10, 64)
		if bizId == 0 {
			var req struct {
				BizID int64 `json:"bizId"`
			}
			httpx.Parse(r, &req)
			bizId = req.BizID
		}
		userId := currentUserId(r)
		db.Where("user_id = ? AND biz_id = ?", userId, bizId).Delete(&LikedRecord{})
		response.Ok(w, r)
	}
}

// IsBizLiked 查询已点赞的业务ID
func IsBizLiked(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		ids := parseIds(r.URL.Query().Get("bizIds"))
		if len(ids) == 0 {
			response.OkWithData(w, r, []int64{})
			return
		}

		var records []LikedRecord
		db.Where("user_id = ? AND biz_id IN ?", userId, ids).Find(&records)

		likedIds := make([]int64, 0, len(records))
		for _, rec := range records {
			likedIds = append(likedIds, rec.BizID)
		}
		response.OkWithData(w, r, likedIds)
	}
}
