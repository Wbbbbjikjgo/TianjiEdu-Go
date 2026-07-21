package handler

import (
	"net/http"
	"strconv"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// LikedRecord 点赞记录
type LikedRecord struct {
	ID     int64 `gorm:"column:id;primaryKey" json:"id"`
	UserID int64 `gorm:"column:user_id" json:"userId"`
	BizID  int64 `gorm:"column:biz_id" json:"bizId"`
	BizType int  `gorm:"column:biz_type" json:"bizType"`
}

func (LikedRecord) TableName() string { return "liked_record" }

// IsBizLiked 查询已点赞的业务ID
func IsBizLiked(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("bizIds")
		userId := r.Context().Value("userId")
		if userId == nil {
			response.OkWithData(w, r, []int64{})
			return
		}
		var records []LikedRecord
		db.Where("user_id = ? AND biz_id IN (?)", userId, idsStr).Find(&records)
		var likedIds []int64
		for _, rec := range records {
			likedIds = append(likedIds, rec.BizID)
		}
		response.OkWithData(w, r, likedIds)
	}
}

// LikeBiz 点赞
func LikeBiz(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			BizID   int64 `json:"bizId"`
			BizType int   `json:"bizType"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		userId := r.Context().Value("userId")
		record := LikedRecord{UserID: userId.(int64), BizID: req.BizID, BizType: req.BizType}
		db.Create(&record)
		response.Ok(w, r)
	}
}

// CancelLike 取消点赞
func CancelLike(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizIdStr := r.URL.Query().Get("bizId")
		bizId, _ := strconv.ParseInt(bizIdStr, 10, 64)
		userId := r.Context().Value("userId")
		db.Where("user_id = ? AND biz_id = ?", userId, bizId).Delete(&LikedRecord{})
		response.Ok(w, r)
	}
}
