package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"tjxt/common/core/ctxdata"
	"tjxt/common/core/response"
	pbAigc "tjxt/rpc/aigc"
	pbCourse "tjxt/rpc/course"
	pbRemark "tjxt/rpc/remark"
	pbSearch "tjxt/rpc/search"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// LearningLesson 学生课程表
type LearningLesson struct {
	ID              int64      `gorm:"column:id;primaryKey" json:"id"`
	UserID          int64      `gorm:"column:user_id" json:"userId"`
	CourseID        int64      `gorm:"column:course_id" json:"courseId"`
	Status          int        `gorm:"column:status" json:"status"`
	WeekFreq        int        `gorm:"column:week_freq" json:"weekFreq"`
	PlanStatus      int        `gorm:"column:plan_status" json:"planStatus"`
	LearnedSections int        `gorm:"column:learned_sections" json:"learnedSections"`
	LatestSectionID *int64     `gorm:"column:latest_section_id" json:"latestSectionId"`
	LatestLearnTime *time.Time `gorm:"column:latest_learn_time" json:"latestLearnTime"`
	ExpireTime      *time.Time `gorm:"column:expire_time" json:"expireTime"`
	CreateTime      time.Time  `gorm:"column:create_time" json:"createTime"`
}

func (LearningLesson) TableName() string { return "learning_lesson" }

// LearningRecord 学习记录
type LearningRecord struct {
	ID         int64      `gorm:"column:id;primaryKey" json:"id"`
	LessonID   int64      `gorm:"column:lesson_id" json:"lessonId"`
	SectionID  int64      `gorm:"column:section_id" json:"sectionId"`
	UserID     int64      `gorm:"column:user_id" json:"userId"`
	Moment     int        `gorm:"column:moment" json:"moment"`
	Finished   int        `gorm:"column:finished" json:"finished"`
	FinishTime *time.Time `gorm:"column:finish_time" json:"finishTime"`
}

func (LearningRecord) TableName() string { return "learning_record" }

// Note 笔记
type Note struct {
	ID             int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID         int64     `gorm:"column:user_id" json:"userId"`
	CourseID       int64     `gorm:"column:course_id" json:"courseId"`
	ChapterID      *int64    `gorm:"column:chapter_id" json:"chapterId"`
	SectionID      *int64    `gorm:"column:section_id" json:"sectionId"`
	NoteMoment     int       `gorm:"column:note_moment" json:"noteMoment"`
	Content        string    `gorm:"column:content" json:"content"`
	IsPrivate      int       `gorm:"column:is_private" json:"isPrivate"`
	Hidden         int       `gorm:"column:hidden" json:"hidden"`
	AuthorID       int64     `gorm:"column:author_id" json:"authorId"`
	GatheredNoteID *int64    `gorm:"column:gathered_note_id" json:"gatheredNoteId"`
	IsGathered     int       `gorm:"column:is_gathered" json:"isGathered"`
	CreateTime     time.Time `gorm:"column:create_time" json:"createTime"`
}

func (Note) TableName() string { return "note" }

// PointsRecord 积分记录
type PointsRecord struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"`
	UserID     int64     `gorm:"column:user_id" json:"userId"`
	Type       int       `gorm:"column:type" json:"type"`
	Points     int       `gorm:"column:points" json:"points"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
}

func (PointsRecord) TableName() string { return "points_record" }

// PointsBoard 积分榜
type PointsBoard struct {
	ID     int64 `gorm:"column:id;primaryKey" json:"id"`
	UserID int64 `gorm:"column:user_id" json:"userId"`
	Points int   `gorm:"column:points" json:"points"`
}

func (PointsBoard) TableName() string { return "points_board" }

// InteractionQuestion 互动提问
type InteractionQuestion struct {
	ID          int64     `gorm:"column:id;primaryKey" json:"id"`
	Title       string    `gorm:"column:title" json:"title"`
	Description string    `gorm:"column:description" json:"description"`
	CourseID    int64     `gorm:"column:course_id" json:"courseId"`
	ChapterID   *int64    `gorm:"column:chapter_id" json:"chapterId"`
	SectionID   *int64    `gorm:"column:section_id" json:"sectionId"`
	UserID      int64     `gorm:"column:user_id" json:"userId"`
	AnswerTimes int       `gorm:"column:answer_times" json:"answerTimes"`
	Anonymity   int       `gorm:"column:anonymity" json:"anonymity"`
	Hidden      int       `gorm:"column:hidden" json:"hidden"`
	Status      int       `gorm:"column:status" json:"status"`
	CreateTime  time.Time `gorm:"column:create_time" json:"createTime"`
}

func (InteractionQuestion) TableName() string { return "interaction_question" }

// InteractionReply 互动回答
type InteractionReply struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"`
	QuestionID int64     `gorm:"column:question_id" json:"questionId"`
	AnswerID   *int64    `gorm:"column:answer_id" json:"answerId"`
	UserID     int64     `gorm:"column:user_id" json:"userId"`
	Content    string    `gorm:"column:content" json:"content"`
	ReplyTimes int       `gorm:"column:reply_times" json:"replyTimes"`
	LikedTimes int       `gorm:"column:liked_times" json:"likedTimes"`
	Hidden     int       `gorm:"column:hidden" json:"hidden"`
	Anonymity  int       `gorm:"column:anonymity" json:"anonymity"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
}

func (InteractionReply) TableName() string { return "interaction_reply" }

func currentUserId(r *http.Request) int64 {
	if id := ctxdata.GetUserId(r.Context()); id > 0 {
		return id
	}
	return 1
}

func pagination(r *http.Request) (int, int) {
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

// ========== 课程(lessons) ==========

// LessonPage 我的课程分页
func LessonPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		page, pageSize := pagination(r)
		query := db.Model(&LearningLesson{}).Where("user_id = ?", userId)
		if status := r.URL.Query().Get("status"); status != "" {
			query = query.Where("status = ?", status)
		}
		var total int64
		query.Count(&total)
		var list []LearningLesson
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// LessonNow 我正在学习的课程
func LessonNow(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		var lessons []LearningLesson
		db.Where("user_id = ? AND status IN (0, 1)", userId).Order("latest_learn_time DESC").Limit(1).Find(&lessons)
		if len(lessons) == 0 {
			response.OkWithData(w, r, nil)
			return
		}
		response.OkWithData(w, r, lessons[0])
	}
}

// LessonDetail 查询我的某门课程
func LessonDetail(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["courseId"], 10, 64)
		var lesson LearningLesson
		if err := db.Where("user_id = ? AND course_id = ?", userId, courseId).First(&lesson).Error; err != nil {
			response.Fail(w, r, "课程不存在")
			return
		}
		response.OkWithData(w, r, lesson)
	}
}

// DeleteLesson 删除我的课程
func DeleteLesson(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["courseId"], 10, 64)
		db.Where("user_id = ? AND course_id = ?", userId, courseId).Delete(&LearningLesson{})
		response.Ok(w, r)
	}
}

// LessonCount 课程学习人数
func LessonCount(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["courseId"], 10, 64)
		var count int64
		db.Model(&LearningLesson{}).Where("course_id = ?", courseId).Distinct("user_id").Count(&count)
		response.OkWithData(w, r, count)
	}
}

// LessonValid 校验课程是否有效（未过期）
func LessonValid(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["courseId"], 10, 64)
		var lesson LearningLesson
		if err := db.Where("user_id = ? AND course_id = ?", userId, courseId).First(&lesson).Error; err != nil {
			response.OkWithData(w, r, map[string]bool{"valid": false})
			return
		}
		valid := lesson.ExpireTime == nil || lesson.ExpireTime.After(time.Now())
		response.OkWithData(w, r, map[string]bool{"valid": valid})
	}
}

// SaveLessonPlan 创建/修改学习计划
func SaveLessonPlan(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CourseID int64 `json:"courseId"`
			WeekFreq int   `json:"weekFreq"`
		}
		if err := httpx.Parse(r, &req); err != nil || req.CourseID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		userId := currentUserId(r)
		db.Model(&LearningLesson{}).
			Where("user_id = ? AND course_id = ?", userId, req.CourseID).
			Updates(map[string]interface{}{"week_freq": req.WeekFreq, "plan_status": 1})
		response.Ok(w, r)
	}
}

// ListLessonPlan 查询学习计划
func ListLessonPlan(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		var list []LearningLesson
		db.Where("user_id = ? AND plan_status = 1", userId).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// ========== 学习记录 ==========

// QueryLearningRecord 查询某课程的学习记录
func QueryLearningRecord(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["courseId"], 10, 64)

		var lesson LearningLesson
		db.Where("user_id = ? AND course_id = ?", userId, courseId).First(&lesson)

		var records []LearningRecord
		db.Where("user_id = ? AND lesson_id = ?", userId, lesson.ID).Find(&records)
		response.OkWithData(w, r, records)
	}
}

// SaveLearningRecord 上报学习记录
func SaveLearningRecord(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CourseID  int64 `json:"courseId"`
			SectionID int64 `json:"sectionId"`
			Moment    int   `json:"moment"`
			Finished  bool  `json:"finished"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		userId := currentUserId(r)

		var lesson LearningLesson
		if err := db.Where("user_id = ? AND course_id = ?", userId, req.CourseID).First(&lesson).Error; err != nil {
			lesson = LearningLesson{UserID: userId, CourseID: req.CourseID, Status: 1}
			db.Create(&lesson)
		}

		finished := 0
		if req.Finished {
			finished = 1
		}
		var record LearningRecord
		if err := db.Where("user_id = ? AND lesson_id = ? AND section_id = ?", userId, lesson.ID, req.SectionID).First(&record).Error; err == nil {
			updates := map[string]interface{}{"moment": req.Moment, "finished": finished}
			if req.Finished {
				now := time.Now()
				updates["finish_time"] = now
			}
			db.Model(&LearningRecord{}).Where("id = ?", record.ID).Updates(updates)
		} else {
			rec := LearningRecord{LessonID: lesson.ID, SectionID: req.SectionID, UserID: userId, Moment: req.Moment, Finished: finished}
			if req.Finished {
				now := time.Now()
				rec.FinishTime = &now
			}
			db.Create(&rec)
		}

		now := time.Now()
		db.Model(&LearningLesson{}).Where("id = ?", lesson.ID).Updates(map[string]interface{}{
			"latest_section_id": req.SectionID,
			"latest_learn_time": now,
			"status":            1,
		})
		response.Ok(w, r)
	}
}

// ========== 笔记 ==========

// NoteCreate 新增笔记
func NoteCreate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var note Note
		if err := httpx.Parse(r, &note); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		note.UserID = currentUserId(r)
		note.AuthorID = note.UserID
		if err := db.Create(&note).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": note.ID})
	}
}

// NotePage 笔记分页（我的笔记 / 课程笔记），并补充课程名与作者昵称
func NotePage(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pagination(r)
		query := deps.DB.Model(&Note{})
		if r.URL.Query().Get("mine") == "true" {
			query = query.Where("user_id = ?", currentUserId(r))
		}
		if courseId := r.URL.Query().Get("courseId"); courseId != "" {
			query = query.Where("course_id = ?", courseId)
		}
		query = deps.applyCourseNameFilter(r.Context(), query, r.URL.Query().Get("courseName"))
		var total int64
		query.Count(&total)
		var list []Note
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)

		courseIds := make([]int64, 0, len(list))
		userIds := make([]int64, 0, len(list))
		for _, n := range list {
			courseIds = append(courseIds, n.CourseID)
			userIds = append(userIds, n.UserID)
		}
		courseNames := deps.courseNames(r.Context(), courseIds)
		userNames := deps.userNames(r.Context(), userIds)

		items := make([]map[string]interface{}, 0, len(list))
		for _, n := range list {
			items = append(items, map[string]interface{}{
				"id": n.ID, "userId": n.UserID, "courseId": n.CourseID, "chapterId": n.ChapterID,
				"sectionId": n.SectionID, "noteMoment": n.NoteMoment, "content": n.Content,
				"isPrivate": n.IsPrivate, "hidden": n.Hidden, "authorId": n.AuthorID, "createTime": n.CreateTime,
				"courseName": courseNames[n.CourseID], "userName": userNames[n.UserID],
			})
		}
		response.OkPage(w, r, total, pages, items)
	}
}

// NoteUpdate 修改笔记
func NoteUpdate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var req struct {
			Content   string `json:"content"`
			IsPrivate int    `json:"isPrivate"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		userId := currentUserId(r)
		db.Model(&Note{}).Where("id = ? AND user_id = ?", id, userId).Updates(map[string]interface{}{
			"content":    req.Content,
			"is_private": req.IsPrivate,
		})
		response.Ok(w, r)
	}
}

// NoteDelete 删除笔记
func NoteDelete(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		userId := currentUserId(r)
		db.Where("id = ? AND user_id = ?", id, userId).Delete(&Note{})
		response.Ok(w, r)
	}
}

// ========== 积分 / 签到 / 榜单 ==========

// TodayPoints 今日积分
func TodayPoints(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		start := time.Now().Truncate(24 * time.Hour)
		type Result struct {
			Points int `gorm:"column:points"`
		}
		var res Result
		db.Model(&PointsRecord{}).
			Select("COALESCE(SUM(points), 0) AS points").
			Where("user_id = ? AND create_time >= ?", userId, start).
			Scan(&res)
		response.OkWithData(w, r, map[string]int{"points": res.Points})
	}
}

// BoardInfo 积分榜（前10）
func BoardInfo(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []PointsBoard
		db.Order("points DESC").Limit(10).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// Sign 签到（写入积分记录，每日一次）
func Sign(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		start := time.Now().Truncate(24 * time.Hour)

		var count int64
		db.Model(&PointsRecord{}).Where("user_id = ? AND type = 2 AND create_time >= ?", userId, start).Count(&count)
		if count > 0 {
			response.Fail(w, r, "今天已签到")
			return
		}
		db.Create(&PointsRecord{UserID: userId, Type: 2, Points: 5})
		db.Model(&PointsBoard{}).Where("user_id = ?", userId).UpdateColumn("points", gorm.Expr("points + 5"))
		response.OkWithData(w, r, map[string]int{"points": 5})
	}
}

// QuerySign 查询本月签到记录
func QuerySign(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		now := time.Now()
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		var list []PointsRecord
		db.Where("user_id = ? AND type = 2 AND create_time >= ?", userId, start).Order("create_time ASC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// ========== 互动问答 ==========

// InteractionQuestionCreate 提问（对齐 Java：创建后通过 Aigc RPC 自动回答）
func InteractionQuestionCreate(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var q InteractionQuestion
		if err := httpx.Parse(r, &q); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		q.UserID = currentUserId(r)
		if err := deps.DB.Create(&q).Error; err != nil {
			response.Fail(w, r, "提问失败")
			return
		}

		// AI 自动回答（失败不影响提问）
		if deps.AigcRpc != nil {
			prompt := fmt.Sprintf("这是一个学生提出的问题，请以专业的角度进行回答，不要随意编造。\n标题：%s \n描述：%s \n", q.Title, q.Description)
			resp, err := deps.AigcRpc.ChatText(r.Context(), &pbAigc.ChatReq{Question: prompt, UserId: q.UserID})
			if err == nil && resp.Answer != "" {
				aiUserId := deps.AiUserId
				if aiUserId == 0 {
					aiUserId = 9999
				}
				reply := InteractionReply{
					QuestionID: q.ID,
					UserID:     aiUserId,
					Content:    resp.Answer,
					Hidden:     0,
					Anonymity:  0,
				}
				if err := deps.DB.Create(&reply).Error; err == nil {
					deps.DB.Model(&InteractionQuestion{}).Where("id = ?", q.ID).UpdateColumn("answer_times", gorm.Expr("answer_times + 1"))
				}
			}
		}

		response.OkWithData(w, r, map[string]int64{"id": q.ID})
	}
}

// InteractionQuestionPage 提问分页，并补充课程名与提问人昵称
func InteractionQuestionPage(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pagination(r)
		query := deps.DB.Model(&InteractionQuestion{}).Where("hidden = 0")
		if courseId := r.URL.Query().Get("courseId"); courseId != "" {
			query = query.Where("course_id = ?", courseId)
		}
		query = deps.applyCourseNameFilter(r.Context(), query, r.URL.Query().Get("courseName"))
		var total int64
		query.Count(&total)
		var list []InteractionQuestion
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)

		courseIds := make([]int64, 0, len(list))
		userIds := make([]int64, 0, len(list))
		for _, q := range list {
			courseIds = append(courseIds, q.CourseID)
			userIds = append(userIds, q.UserID)
		}
		courseNames := deps.courseNames(r.Context(), courseIds)
		userNames := deps.userNames(r.Context(), userIds)

		items := make([]map[string]interface{}, 0, len(list))
		for _, q := range list {
			items = append(items, map[string]interface{}{
				"id": q.ID, "title": q.Title, "description": q.Description, "courseId": q.CourseID,
				"chapterId": q.ChapterID, "sectionId": q.SectionID, "userId": q.UserID,
				"answerTimes": q.AnswerTimes, "anonymity": q.Anonymity, "hidden": q.Hidden,
				"status": q.Status, "createTime": q.CreateTime,
				"courseName": courseNames[q.CourseID], "userName": userNames[q.UserID],
			})
		}
		response.OkPage(w, r, total, pages, items)
	}
}

// InteractionQuestionDetail 提问详情，补充提问人/回答人昵称、课程名、点赞状态
func InteractionQuestionDetail(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var q InteractionQuestion
		if err := deps.DB.Where("id = ?", id).First(&q).Error; err != nil {
			response.Fail(w, r, "问题不存在")
			return
		}
		var replies []InteractionReply
		deps.DB.Where("question_id = ? AND hidden = 0", id).Order("create_time ASC").Find(&replies)

		userIds := []int64{q.UserID}
		replyIds := make([]int64, 0, len(replies))
		for _, rep := range replies {
			userIds = append(userIds, rep.UserID)
			replyIds = append(replyIds, rep.ID)
		}
		userNames := deps.userNames(r.Context(), userIds)
		courseNames := deps.courseNames(r.Context(), []int64{q.CourseID})
		liked := deps.likedBizIds(r.Context(), currentUserId(r), replyIds)

		replyItems := make([]map[string]interface{}, 0, len(replies))
		for _, rep := range replies {
			replyItems = append(replyItems, map[string]interface{}{
				"id": rep.ID, "questionId": rep.QuestionID, "answerId": rep.AnswerID, "userId": rep.UserID,
				"content": rep.Content, "replyTimes": rep.ReplyTimes, "likedTimes": rep.LikedTimes,
				"hidden": rep.Hidden, "anonymity": rep.Anonymity, "createTime": rep.CreateTime,
				"userName": userNames[rep.UserID], "liked": liked[rep.ID],
			})
		}

		questionItem := map[string]interface{}{
			"id": q.ID, "title": q.Title, "description": q.Description, "courseId": q.CourseID,
			"chapterId": q.ChapterID, "sectionId": q.SectionID, "userId": q.UserID,
			"answerTimes": q.AnswerTimes, "anonymity": q.Anonymity, "hidden": q.Hidden,
			"status": q.Status, "createTime": q.CreateTime,
			"courseName": courseNames[q.CourseID], "userName": userNames[q.UserID],
		}
		response.OkWithData(w, r, map[string]interface{}{"question": questionItem, "replies": replyItems})
	}
}

// InteractionReplyCreate 回答
func InteractionReplyCreate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var rep InteractionReply
		if err := httpx.Parse(r, &rep); err != nil || rep.QuestionID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		rep.UserID = currentUserId(r)
		if err := db.Create(&rep).Error; err != nil {
			response.Fail(w, r, "回答失败")
			return
		}
		db.Model(&InteractionQuestion{}).Where("id = ?", rep.QuestionID).UpdateColumn("answer_times", gorm.Expr("answer_times + 1"))
		response.OkWithData(w, r, map[string]int64{"id": rep.ID})
	}
}

// InteractionReplyPage 回答分页，并补充回答人昵称与点赞状态
func InteractionReplyPage(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pagination(r)
		query := deps.DB.Model(&InteractionReply{}).Where("hidden = 0")
		if questionId := r.URL.Query().Get("questionId"); questionId != "" {
			query = query.Where("question_id = ?", questionId)
		}
		var total int64
		query.Count(&total)
		var list []InteractionReply
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time ASC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)

		userIds := make([]int64, 0, len(list))
		replyIds := make([]int64, 0, len(list))
		for _, rep := range list {
			userIds = append(userIds, rep.UserID)
			replyIds = append(replyIds, rep.ID)
		}
		userNames := deps.userNames(r.Context(), userIds)
		liked := deps.likedBizIds(r.Context(), currentUserId(r), replyIds)

		items := make([]map[string]interface{}, 0, len(list))
		for _, rep := range list {
			items = append(items, map[string]interface{}{
				"id": rep.ID, "questionId": rep.QuestionID, "answerId": rep.AnswerID, "userId": rep.UserID,
				"content": rep.Content, "replyTimes": rep.ReplyTimes, "likedTimes": rep.LikedTimes,
				"hidden": rep.Hidden, "anonymity": rep.Anonymity, "createTime": rep.CreateTime,
				"userName": userNames[rep.UserID], "liked": liked[rep.ID],
			})
		}
		response.OkPage(w, r, total, pages, items)
	}
}

// ===== 依赖与 RPC 数据补充 =====

// Deps 学习 API 依赖（DB + 其它模块 RPC）
type Deps struct {
	DB        *gorm.DB
	CourseRpc pbCourse.CourseServiceClient
	UserRpc   pbUser.UserServiceClient
	RemarkRpc pbRemark.RemarkServiceClient
	AigcRpc   pbAigc.AigcServiceClient
	SearchRpc pbSearch.SearchServiceClient
	AiUserId  int64
}

// applyCourseNameFilter 按课程名过滤：通过 Search RPC 查课程ID，再过滤 course_id
func (d *Deps) applyCourseNameFilter(ctx context.Context, query *gorm.DB, courseName string) *gorm.DB {
	if courseName == "" {
		return query
	}
	if d.SearchRpc == nil {
		return query
	}
	resp, err := d.SearchRpc.QueryCoursesIdByName(ctx, &pbSearch.KeywordReq{Keyword: courseName})
	if err != nil || len(resp.Ids) == 0 {
		return query.Where("1 = 0")
	}
	return query.Where("course_id IN ?", resp.Ids)
}

func dedupIds(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func (d *Deps) courseNames(ctx context.Context, ids []int64) map[int64]string {
	result := make(map[int64]string)
	ids = dedupIds(ids)
	if d.CourseRpc == nil || len(ids) == 0 {
		return result
	}
	if resp, err := d.CourseRpc.GetSimpleInfoList(ctx, &pbCourse.CourseIdsReq{Ids: ids}); err == nil {
		for _, c := range resp.Items {
			result[c.Id] = c.Name
		}
	}
	return result
}

func (d *Deps) userNames(ctx context.Context, ids []int64) map[int64]string {
	result := make(map[int64]string)
	ids = dedupIds(ids)
	if d.UserRpc == nil || len(ids) == 0 {
		return result
	}
	if resp, err := d.UserRpc.QueryUserByIds(ctx, &pbUser.UserIdsReq{Ids: ids}); err == nil {
		for _, u := range resp.Users {
			result[u.Id] = u.Username
		}
	}
	return result
}

func (d *Deps) likedBizIds(ctx context.Context, userId int64, ids []int64) map[int64]bool {
	result := make(map[int64]bool)
	ids = dedupIds(ids)
	if d.RemarkRpc == nil || len(ids) == 0 {
		return result
	}
	if resp, err := d.RemarkRpc.IsBizLiked(ctx, &pbRemark.BizIdsReq{BizIds: ids, UserId: userId}); err == nil {
		for _, id := range resp.LikedBizIds {
			result[id] = true
		}
	}
	return result
}

// ========== 笔记采集 / 问答修改删除 / 管理端 ==========

// NoteGather 采集笔记
func NoteGather(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		userId := currentUserId(r)
		var origin Note
		if err := db.Where("id = ?", id).First(&origin).Error; err != nil {
			response.Fail(w, r, "笔记不存在")
			return
		}
		gid := origin.ID
		note := Note{
			UserID: userId, CourseID: origin.CourseID, ChapterID: origin.ChapterID,
			SectionID: origin.SectionID, NoteMoment: origin.NoteMoment, Content: origin.Content,
			AuthorID: userId, GatheredNoteID: &gid, IsGathered: 1,
		}
		if err := db.Create(&note).Error; err != nil {
			response.Fail(w, r, "采集失败")
			return
		}
		response.Ok(w, r)
	}
}

// NoteUngather 取消采集
func NoteUngather(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Where("user_id = ? AND gathered_note_id = ?", currentUserId(r), id).Delete(&Note{})
		response.Ok(w, r)
	}
}

// InteractionQuestionUpdate 修改提问
func InteractionQuestionUpdate(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var req struct {
			Title       string `json:"title"`
			Description string `json:"description"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		db.Model(&InteractionQuestion{}).Where("id = ? AND user_id = ?", id, currentUserId(r)).Updates(map[string]interface{}{
			"title": req.Title, "description": req.Description,
		})
		response.Ok(w, r)
	}
}

// InteractionQuestionDelete 删除提问
func InteractionQuestionDelete(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Where("id = ? AND user_id = ?", id, currentUserId(r)).Delete(&InteractionQuestion{})
		db.Where("question_id = ?", id).Delete(&InteractionReply{})
		response.Ok(w, r)
	}
}

// NoteAdminPage 管理端笔记分页
func NoteAdminPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pagination(r)
		query := db.Model(&Note{})
		if h := r.URL.Query().Get("hidden"); h != "" {
			query = query.Where("hidden = ?", h)
		}
		var total int64
		query.Count(&total)
		var list []Note
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// NoteAdminHide 管理端隐藏/显示笔记
func NoteAdminHide(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		hidden, _ := strconv.Atoi(pathvar.Vars(r)["hidden"])
		db.Model(&Note{}).Where("id = ?", id).Update("hidden", hidden)
		response.Ok(w, r)
	}
}

// InteractionQuestionAdminPage 管理端提问分页
func InteractionQuestionAdminPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pagination(r)
		query := db.Model(&InteractionQuestion{})
		if h := r.URL.Query().Get("hidden"); h != "" {
			query = query.Where("hidden = ?", h)
		}
		var total int64
		query.Count(&total)
		var list []InteractionQuestion
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// InteractionQuestionAdminHide 管理端隐藏/显示提问
func InteractionQuestionAdminHide(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		hidden, _ := strconv.Atoi(pathvar.Vars(r)["hidden"])
		db.Model(&InteractionQuestion{}).Where("id = ?", id).Update("hidden", hidden)
		response.Ok(w, r)
	}
}

// InteractionReplyAdminPage 管理端回答分页
func InteractionReplyAdminPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pagination(r)
		query := db.Model(&InteractionReply{})
		if h := r.URL.Query().Get("hidden"); h != "" {
			query = query.Where("hidden = ?", h)
		}
		var total int64
		query.Count(&total)
		var list []InteractionReply
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// InteractionReplyAdminHide 管理端隐藏/显示回答
func InteractionReplyAdminHide(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		hidden, _ := strconv.Atoi(pathvar.Vars(r)["hidden"])
		db.Model(&InteractionReply{}).Where("id = ?", id).Update("hidden", hidden)
		response.Ok(w, r)
	}
}

// BoardSeasons 积分榜赛季列表
func BoardSeasons(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		seasons := make([]string, 0, 6)
		for i := 0; i < 6; i++ {
			t := now.AddDate(0, -i*6, 0)
			half := 1
			if t.Month() > 6 {
				half = 2
			}
			seasons = append(seasons, fmt.Sprintf("%d-S%d", t.Year(), half))
		}
		response.OkWithData(w, r, seasons)
	}
}
