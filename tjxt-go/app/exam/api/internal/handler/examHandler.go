package handler

import (
	"net/http"
	"strconv"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// Question 题目
type Question struct {
	ID       int64  `gorm:"column:id;primaryKey" json:"id"`
	Name     string `gorm:"column:name" json:"name"`
	Type     int    `gorm:"column:type" json:"type"`
	Score    int    `gorm:"column:score" json:"score"`
	Answer   string `gorm:"column:answer" json:"-"`
	Creater  int64  `gorm:"column:creater" json:"creater"`
}

func (Question) TableName() string { return "question" }

// QuestionBiz 题目业务关联
type QuestionBiz struct {
	ID         int64 `gorm:"column:id;primaryKey" json:"id"`
	QuestionID int64 `gorm:"column:question_id" json:"questionId"`
	BizID      int64 `gorm:"column:biz_id" json:"bizId"`
}

func (QuestionBiz) TableName() string { return "question_biz" }

// QueryQuestions 查询题目列表
func QueryQuestions(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("ids")
		var questions []Question
		db.Where("id IN (?)", idsStr).Find(&questions)
		response.OkWithData(w, r, questions)
	}
}

// SaveQuestionBizBatch 批量保存题目业务关联
func SaveQuestionBizBatch(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req []struct {
			BizID      int64 `json:"bizId"`
			QuestionID int64 `json:"questionId"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		for _, item := range req {
			db.Create(&QuestionBiz{BizID: item.BizID, QuestionID: item.QuestionID})
		}
		response.Ok(w, r)
	}
}

// QueryQuestionScores 查询题目分数
func QueryQuestionScores(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("ids")
		var questions []Question
		db.Where("id IN (?)", idsStr).Find(&questions)
		scores := make(map[int64]int)
		for _, q := range questions {
			scores[q.ID] = q.Score
		}
		response.OkWithData(w, r, scores)
	}
}

// CountTeacherQuestions 统计教师出题数
func CountTeacherQuestions(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("ids")
		type Result struct {
			Creater int64 `json:"creater"`
			Count   int   `json:"count"`
		}
		var results []Result
		db.Model(&Question{}).Select("creater, COUNT(*) as count").Where("creater IN (?)", idsStr).Group("creater").Scan(&results)
		m := make(map[int64]int)
		for _, r := range results {
			m[r.Creater] = r.Count
		}
		response.OkWithData(w, r, m)
	}
}

// 确保包使用
var _ = strconv.Itoa
