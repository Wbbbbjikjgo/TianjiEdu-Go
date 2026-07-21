package handler

import (
	"net/http"
	"strconv"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// LearningRecord 学习记录
type LearningRecord struct {
	ID        int64 `gorm:"column:id;primaryKey" json:"id"`
	UserID    int64 `gorm:"column:user_id" json:"userId"`
	CourseID  int64 `gorm:"column:course_id" json:"courseId"`
	SectionID int64 `gorm:"column:section_id" json:"sectionId"`
	Finished  int   `gorm:"column:finished" json:"finished"`
}

func (LearningRecord) TableName() string { return "learning_record" }

// SignRecord 签到记录
type SignRecord struct {
	ID     int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID int64  `gorm:"column:user_id" json:"userId"`
	Year   int    `gorm:"column:year" json:"year"`
	Month  int    `gorm:"column:month" json:"month"`
	Day    int    `gorm:"column:day" json:"day"`
	Points int    `gorm:"column:points" json:"points"`
}

func (SignRecord) TableName() string { return "sign_record" }

// CountLearningByCourse 统计课程学习人数
func CountLearningByCourse(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseIdStr := httpx.PathVar(r, "courseId")
		courseId, _ := strconv.ParseInt(courseIdStr, 10, 64)
		var count int64
		db.Model(&LearningRecord{}).Where("course_id = ?", courseId).Distinct("user_id").Count(&count)
		response.OkWithData(w, r, count)
	}
}

// QueryLearningRecord 查询学习记录
func QueryLearningRecord(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseIdStr := httpx.PathVar(r, "courseId")
		courseId, _ := strconv.ParseInt(courseIdStr, 10, 64)
		userId := r.Context().Value("userId")

		var records []LearningRecord
		db.Where("course_id = ? AND user_id = ?", courseId, userId).Find(&records)
		response.OkWithData(w, r, records)
	}
}

// Sign 签到
func Sign(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := r.Context().Value("userId")
		if userId == nil {
			response.Fail(w, r, "请先登录")
			return
		}
		response.Ok(w, r)
	}
}
