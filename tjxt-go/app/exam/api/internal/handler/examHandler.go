package handler

import (
	"net/http"
	"strconv"
	"strings"

	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// Question 题目
type Question struct {
	ID           int64  `gorm:"column:id;primaryKey" json:"id"`
	Name         string `gorm:"column:name" json:"name"`
	Type         int    `gorm:"column:type" json:"type"`
	Difficulty   int    `gorm:"column:difficulty" json:"difficulty"`
	CateId1      int64  `gorm:"column:cate_id1" json:"cateId1"`
	CateId2      int64  `gorm:"column:cate_id2" json:"cateId2"`
	CateId3      int64  `gorm:"column:cate_id3" json:"cateId3"`
	Score        int    `gorm:"column:score" json:"score"`
	CorrectTimes int    `gorm:"column:correct_times" json:"correctTimes"`
	AnswerTimes  int    `gorm:"column:answer_times" json:"answerTimes"`
	Creater      int64  `gorm:"column:creater" json:"creater"`
}

func (Question) TableName() string { return "question" }

// QuestionDetail 题目详情
type QuestionDetail struct {
	ID       int64  `gorm:"column:id;primaryKey" json:"id"`
	Options  string `gorm:"column:options" json:"options"`
	Answer   string `gorm:"column:answer" json:"answer"`
	Analysis string `gorm:"column:analysis" json:"analysis"`
}

func (QuestionDetail) TableName() string { return "question_detail" }

// QuestionBiz 题目业务关联
type QuestionBiz struct {
	ID         int64 `gorm:"column:id;primaryKey" json:"id"`
	BizID      int64 `gorm:"column:biz_id" json:"bizId"`
	QuestionID int64 `gorm:"column:question_id" json:"questionId"`
}

func (QuestionBiz) TableName() string { return "question_biz" }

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

// ========== 题目 ==========

// SaveQuestion 新增题目
func SaveQuestion(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Question
			Options  string `json:"options"`
			Answer   string `json:"answer"`
			Analysis string `json:"analysis"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if req.Name == "" {
			response.Fail(w, r, "题干不能为空")
			return
		}
		req.Question.Creater = currentUserId(r)
		if err := db.Create(&req.Question).Error; err != nil {
			response.Fail(w, r, "新增失败")
			return
		}
		detail := QuestionDetail{ID: req.Question.ID, Options: req.Options, Answer: req.Answer, Analysis: req.Analysis}
		db.Create(&detail)
		response.OkWithData(w, r, map[string]int64{"id": req.Question.ID})
	}
}

// UpdateQuestion 更新题目
func UpdateQuestion(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var req struct {
			Question
			Options  string `json:"options"`
			Answer   string `json:"answer"`
			Analysis string `json:"analysis"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		req.Question.ID = id
		db.Model(&Question{}).Where("id = ?", id).Updates(map[string]interface{}{
			"name":       req.Name,
			"type":       req.Type,
			"difficulty": req.Difficulty,
			"score":      req.Score,
			"cate_id1":   req.CateId1,
			"cate_id2":   req.CateId2,
			"cate_id3":   req.CateId3,
		})
		db.Where("id = ?", id).Delete(&QuestionDetail{})
		db.Create(&QuestionDetail{ID: id, Options: req.Options, Answer: req.Answer, Analysis: req.Analysis})
		response.Ok(w, r)
	}
}

// DeleteQuestion 删除题目
func DeleteQuestion(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Where("id = ?", id).Delete(&Question{})
		db.Where("id = ?", id).Delete(&QuestionDetail{})
		db.Where("question_id = ?", id).Delete(&QuestionBiz{})
		response.Ok(w, r)
	}
}

// QuestionPage 题目分页
func QuestionPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("pageNo"))
		if page < 1 {
			page = 1
		}
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		if pageSize < 1 {
			pageSize = 10
		}

		query := db.Model(&Question{})
		if name := r.URL.Query().Get("name"); name != "" {
			query = query.Where("name LIKE ?", "%"+name+"%")
		}
		if t := r.URL.Query().Get("type"); t != "" {
			query = query.Where("type = ?", t)
		}

		var total int64
		query.Count(&total)
		var list []Question
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// QuestionDetailById 题目详情
func QuestionDetailById(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var q Question
		if err := db.Where("id = ?", id).First(&q).Error; err != nil {
			response.Fail(w, r, "题目不存在")
			return
		}
		var d QuestionDetail
		db.Where("id = ?", id).First(&d)
		response.OkWithData(w, r, map[string]interface{}{"question": q, "detail": d})
	}
}

// QuestionList 批量查询题目
func QuestionList(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids := parseIds(r.URL.Query().Get("ids"))
		var list []Question
		if len(ids) > 0 {
			db.Where("id IN ?", ids).Find(&list)
		}
		response.OkWithData(w, r, list)
	}
}

// QuestionScores 查询题目分数
func QuestionScores(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids := parseIds(r.URL.Query().Get("ids"))
		var list []Question
		if len(ids) > 0 {
			db.Where("id IN ?", ids).Find(&list)
		}
		scores := make(map[int64]int, len(list))
		for _, q := range list {
			scores[q.ID] = q.Score
		}
		response.OkWithData(w, r, scores)
	}
}

// QuestionNumOfTeacher 统计教师出题数
func QuestionNumOfTeacher(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids := parseIds(r.URL.Query().Get("ids"))
		type Result struct {
			Creater int64 `json:"creater"`
			Count   int   `json:"count"`
		}
		var results []Result
		query := db.Model(&Question{}).Select("creater, COUNT(*) as count").Group("creater")
		if len(ids) > 0 {
			query = query.Where("creater IN ?", ids)
		}
		query.Scan(&results)
		m := make(map[int64]int, len(results))
		for _, res := range results {
			m[res.Creater] = res.Count
		}
		response.OkWithData(w, r, m)
	}
}

// CheckQuestionName 校验题目名称
func CheckQuestionName(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		var count int64
		db.Model(&Question{}).Where("name = ?", name).Count(&count)
		response.OkWithData(w, r, map[string]bool{"exists": count > 0})
	}
}

// ========== 题目业务关联 ==========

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

// QueryQuestionBizByBizId 根据业务ID查询题目关联
func QueryQuestionBizByBizId(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var list []QuestionBiz
		db.Where("biz_id = ?", bizId).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// QueryQuestionBizList 批量查询题目关联
func QueryQuestionBizList(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids := parseIds(r.URL.Query().Get("ids"))
		var list []QuestionBiz
		if len(ids) > 0 {
			db.Where("biz_id IN ?", ids).Find(&list)
		}
		response.OkWithData(w, r, list)
	}
}

// QueryQuestionBizScores 根据业务ID查询题目总分
func QueryQuestionBizScores(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids := parseIds(r.URL.Query().Get("ids"))
		type Result struct {
			BizID int64 `gorm:"column:biz_id"`
			Score int   `gorm:"column:score"`
		}
		var results []Result
		query := db.Table("question_biz qb").
			Select("qb.biz_id AS biz_id, COALESCE(SUM(q.score), 0) AS score").
			Joins("JOIN question q ON q.id = qb.question_id")
		if len(ids) > 0 {
			query = query.Where("qb.biz_id IN ?", ids)
		}
		query.Group("qb.biz_id").Scan(&results)

		m := make(map[int64]int, len(results))
		for _, res := range results {
			m[res.BizID] = res.Score
		}
		response.OkWithData(w, r, m)
	}
}

// QuestionListOfBiz 查询某业务的题目列表
func QuestionListOfBiz(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bizId, _ := strconv.ParseInt(r.URL.Query().Get("bizId"), 10, 64)
		var questions []Question
		db.Table("question q").
			Joins("JOIN question_biz qb ON qb.question_id = q.id").
			Where("qb.biz_id = ?", bizId).
			Find(&questions)
		response.OkWithData(w, r, questions)
	}
}
