package handler

import (
	"net/http"
	"strconv"
	"time"

	"tjxt/app/course/api/internal/model"
	"tjxt/app/course/api/internal/svc"
	"tjxt/common/core/response"
	pbExam "tjxt/rpc/exam"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// ========== 课程接口 ==========

type CourseBaseInfoVO struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	CourseType    int    `json:"courseType"`
	CoverUrl      string `json:"coverUrl"`
	FirstCateId   int64  `json:"firstCateId"`
	SecondCateId  int64  `json:"secondCateId"`
	ThirdCateId   int64  `json:"thirdCateId"`
	Free          int    `json:"free"`
	Price         int    `json:"price"`
	Status        int    `json:"status"`
	Score         int    `json:"score"`
	SectionNum    int    `json:"sectionNum"`
	MediaDuration int    `json:"mediaDuration"`
}

// GetCourseBaseInfo 获取课程基础信息
func GetCourseBaseInfo(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			response.Fail(w, r, "无效的课程ID")
			return
		}

		var course model.Course
		if err := svcCtx.DB.Where("id = ? AND deleted = 0", id).First(&course).Error; err != nil {
			response.Fail(w, r, "课程不存在")
			return
		}

		vo := CourseBaseInfoVO{
			ID: course.ID, Name: course.Name, CourseType: course.CourseType,
			CoverUrl: course.CoverUrl, FirstCateId: course.FirstCateId,
			SecondCateId: course.SecondCateId, ThirdCateId: course.ThirdCateId,
			Free: course.Free, Price: course.Price, Status: course.Status,
			Score: course.Score, SectionNum: course.SectionNum, MediaDuration: course.MediaDuration,
		}
		response.OkWithData(w, r, vo)
	}
}

// SaveCourseBaseInfo 保存课程基本信息
func SaveCourseBaseInfo(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name         string `json:"name"`
			CourseType   int    `json:"courseType"`
			CoverUrl     string `json:"coverUrl"`
			FirstCateId  int64  `json:"firstCateId"`
			SecondCateId int64  `json:"secondCateId"`
			ThirdCateId  int64  `json:"thirdCateId"`
			Free         int    `json:"free"`
			Price        int    `json:"price"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}

		course := model.Course{
			Name: req.Name, CourseType: req.CourseType, CoverUrl: req.CoverUrl,
			FirstCateId: req.FirstCateId, SecondCateId: req.SecondCateId,
			ThirdCateId: req.ThirdCateId, Free: req.Free, Price: req.Price,
			Status: 1, Step: 1,
		}
		if err := svcCtx.DB.Create(&course).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": course.ID})
	}
}

// UpShelfCourse 课程上架
func UpShelfCourse(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `json:"id"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := svcCtx.DB.Model(&model.Course{}).Where("id = ?", req.ID).Update("status", 2).Error; err != nil {
			response.Fail(w, r, "上架失败")
			return
		}
		response.Ok(w, r)
	}
}

// DownShelfCourse 课程下架
func DownShelfCourse(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID int64 `json:"id"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if err := svcCtx.DB.Model(&model.Course{}).Where("id = ?", req.ID).Update("status", 3).Error; err != nil {
			response.Fail(w, r, "下架失败")
			return
		}
		response.Ok(w, r)
	}
}

// DeleteCourse 删除课程
func DeleteCourse(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			response.Fail(w, r, "无效的课程ID")
			return
		}
		if err := svcCtx.DB.Model(&model.Course{}).Where("id = ?", id).Update("deleted", 1).Error; err != nil {
			response.Fail(w, r, "删除失败")
			return
		}
		response.Ok(w, r)
	}
}

// CoursePage 管理端课程分页搜索
func CoursePage(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		keyword := r.URL.Query().Get("keyword")
		if page < 1 {
			page = 1
		}
		if pageSize < 1 {
			pageSize = 10
		}

		var total int64
		var courses []model.Course
		query := svcCtx.DB.Model(&model.Course{}).Where("deleted = 0")
		if keyword != "" {
			query = query.Where("name LIKE ?", "%"+keyword+"%")
		}
		query.Count(&total)
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("create_time DESC").Find(&courses)

		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, courses)
	}
}

// CheckCourseName 校验课程名称是否存在
func CheckCourseName(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		idStr := r.URL.Query().Get("id")
		id, _ := strconv.ParseInt(idStr, 10, 64)

		query := svcCtx.DB.Model(&model.Course{}).Where("name = ? AND deleted = 0", name)
		if id > 0 {
			query = query.Where("id != ?", id)
		}
		var count int64
		query.Count(&count)
		response.OkWithData(w, r, map[string]bool{"exists": count > 0})
	}
}

// GetCourseCatalogs 查询课程目录
func GetCourseCatalogs(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			response.Fail(w, r, "无效的课程ID")
			return
		}
		var catalogues []model.Catalogue
		svcCtx.DB.Where("course_id = ?", id).Order("`order` ASC").Find(&catalogues)
		response.OkWithData(w, r, catalogues)
	}
}

// GetCourseTeachers 查询课程教师
func GetCourseTeachers(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			response.Fail(w, r, "无效的课程ID")
			return
		}
		var teachers []model.CourseTeacher
		svcCtx.DB.Where("course_id = ?", id).Find(&teachers)
		response.OkWithData(w, r, teachers)
	}
}

// ========== 分类接口 ==========

// CategoryList 查询分类列表
func CategoryList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		parentIdStr := r.URL.Query().Get("parentId")
		var categories []model.Category
		query := svcCtx.DB.Where("deleted = 0 AND status = 1")
		if parentIdStr != "" {
			parentId, _ := strconv.ParseInt(parentIdStr, 10, 64)
			query = query.Where("parent_id = ?", parentId)
		}
		query.Order("priority ASC").Find(&categories)
		response.OkWithData(w, r, categories)
	}
}

// AddCategory 新增分类
func AddCategory(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name     string `json:"name"`
			ParentID int64  `json:"parentId"`
			Level    int    `json:"level"`
			Priority int    `json:"priority"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		cat := model.Category{Name: req.Name, ParentID: req.ParentID, Level: req.Level, Priority: req.Priority, Status: 1}
		if err := svcCtx.DB.Create(&cat).Error; err != nil {
			response.Fail(w, r, "新增失败")
			return
		}
		response.Ok(w, r)
	}
}

// DeleteCategory 删除分类
func DeleteCategory(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			response.Fail(w, r, "无效的分类ID")
			return
		}
		svcCtx.DB.Model(&model.Category{}).Where("id = ?", id).Update("deleted", 1)
		response.Ok(w, r)
	}
}

// UpdateCategory 更新分类
func UpdateCategory(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID       int64  `json:"id"`
			Name     string `json:"name"`
			Priority int    `json:"priority"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		svcCtx.DB.Model(&model.Category{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
			"name": req.Name, "priority": req.Priority,
		})
		response.Ok(w, r)
	}
}

// GetAllCategories 获取所有分类（树形）
func GetAllCategories(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var categories []model.Category
		svcCtx.DB.Where("deleted = 0 AND status = 1").Order("priority ASC").Find(&categories)
		response.OkWithData(w, r, categories)
	}
}

// GetAllOfOneLevel 获取所有一级分类
func GetAllOfOneLevel(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var categories []model.Category
		svcCtx.DB.Where("deleted = 0 AND status = 1 AND level = 1").Order("priority ASC").Find(&categories)
		response.OkWithData(w, r, categories)
	}
}

// ========== 章节目录接口 ==========

// BatchQueryCatalogue 批量查询章节
func BatchQueryCatalogue(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("ids")
		if idsStr == "" {
			response.OkWithData(w, r, []interface{}{})
			return
		}
		var catalogues []model.Catalogue
		svcCtx.DB.Where("id IN (?)", idsStr).Find(&catalogues)
		response.OkWithData(w, r, catalogues)
	}
}

// ========== 课程题目业务（对齐 Java：保存/查询小节题目并调用 ExamClient） ==========

// CourseSubject 课程题目关系表
type CourseSubject struct {
	ID        int64 `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CourseID  int64 `gorm:"column:course_id" json:"courseId"`
	SubjectID int64 `gorm:"column:subject_id" json:"subjectId"`
}

func (CourseSubject) TableName() string { return "course_subject" }

// SaveCourseSubjects 保存课程题目并同步到 Exam 的题目业务关联
func SaveCourseSubjects(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		if courseId == 0 {
			response.Fail(w, r, "无效的课程ID")
			return
		}
		var req struct {
			SubjectIds []int64 `json:"subjectIds"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}

		if err := svcCtx.DB.Where("course_id = ?", courseId).Delete(&CourseSubject{}).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		for _, sid := range req.SubjectIds {
			svcCtx.DB.Create(&CourseSubject{CourseID: courseId, SubjectID: sid})
		}

		// 同步到 Exam：question_biz(biz_id=courseId, question_id=subjectId)
		if svcCtx.ExamRpc != nil && len(req.SubjectIds) > 0 {
			items := make([]*pbExam.QuestionBizItem, 0, len(req.SubjectIds))
			for _, sid := range req.SubjectIds {
				items = append(items, &pbExam.QuestionBizItem{BizId: courseId, QuestionId: sid})
			}
			_, _ = svcCtx.ExamRpc.SaveQuestionBizInfoBatch(r.Context(), &pbExam.QuestionBizBatchReq{Items: items})
		}

		response.Ok(w, r)
	}
}

// GetCourseSubjects 查询课程题目（通过 Exam RPC 取题目名称）
func GetCourseSubjects(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var subjects []CourseSubject
		svcCtx.DB.Where("course_id = ?", courseId).Find(&subjects)

		ids := make([]int64, 0, len(subjects))
		for _, s := range subjects {
			ids = append(ids, s.SubjectID)
		}

		nameMap := make(map[int64]string)
		if svcCtx.ExamRpc != nil && len(ids) > 0 {
			if resp, err := svcCtx.ExamRpc.QueryQuestionByIds(r.Context(), &pbExam.QuestionIdsReq{Ids: ids}); err == nil {
				for _, q := range resp.Items {
					nameMap[q.Id] = q.Name
				}
			}
		}

		type item struct {
			SubjectID int64  `json:"subjectId"`
			Name      string `json:"name"`
		}
		items := make([]item, 0, len(subjects))
		for _, s := range subjects {
			items = append(items, item{SubjectID: s.SubjectID, Name: nameMap[s.SubjectID]})
		}
		response.OkWithData(w, r, items)
	}
}

// ========== 课程其它接口（对齐 Java CourseController） ==========

// CourseSimpleInfoList 批量查询课程简要信息
func CourseSimpleInfoList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("ids")
		type C struct {
			ID         int64  `gorm:"column:id" json:"id"`
			Name       string `gorm:"column:name" json:"name"`
			CoverUrl   string `gorm:"column:cover_url" json:"coverUrl"`
			Price      int    `gorm:"column:price" json:"price"`
			SectionNum int    `gorm:"column:section_num" json:"sectionNum"`
		}
		var list []C
		svcCtx.DB.Raw("SELECT id, name, cover_url, price, section_num FROM course WHERE id IN (?) AND deleted = 0", idsStr).Scan(&list)
		response.OkWithData(w, r, list)
	}
}

// SaveCourseTeachers 保存课程教师
func SaveCourseTeachers(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CourseID   int64   `json:"courseId"`
			TeacherIds []int64 `json:"teacherIds"`
		}
		if err := httpx.Parse(r, &req); err != nil || req.CourseID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		svcCtx.DB.Exec("DELETE FROM course_teacher WHERE course_id = ?", req.CourseID)
		base := time.Now().UnixNano() / 1e6
		for i, tid := range req.TeacherIds {
			svcCtx.DB.Exec("INSERT INTO course_teacher (id, course_id, teacher_id, is_show, c_index) VALUES (?, ?, ?, 1, ?)",
				base+int64(i), req.CourseID, tid, i+1)
		}
		response.Ok(w, r)
	}
}

// CatalogueIndexList 课程目录索引列表
func CatalogueIndexList(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var list []model.Catalogue
		svcCtx.DB.Where("course_id = ? AND deleted = 0", courseId).Order("c_index ASC").Find(&list)
		response.OkWithData(w, r, list)
	}
}

// CheckBeforeUpShelf 上架前校验
func CheckBeforeUpShelf(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var sectionWithoutMedia, practiceCount, subjectCount int64
		svcCtx.DB.Raw("SELECT COUNT(*) FROM course_catalogue WHERE course_id = ? AND type = 2 AND (media_id IS NULL OR media_id = 0) AND deleted = 0", courseId).Scan(&sectionWithoutMedia)
		svcCtx.DB.Raw("SELECT COUNT(*) FROM course_catalogue WHERE course_id = ? AND type = 3 AND deleted = 0", courseId).Scan(&practiceCount)
		svcCtx.DB.Raw("SELECT COUNT(*) FROM course_subject WHERE course_id = ?", courseId).Scan(&subjectCount)

		pass := sectionWithoutMedia == 0 && (practiceCount == 0 || subjectCount > 0)
		response.OkWithData(w, r, map[string]interface{}{
			"pass":                pass,
			"sectionWithoutMedia": sectionWithoutMedia,
			"practiceCount":       practiceCount,
			"subjectCount":        subjectCount,
		})
	}
}

// SaveCourseMedia 保存小节媒资
func SaveCourseMedia(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var req struct {
			CatalogueID int64  `json:"catalogueId"`
			MediaID     int64  `json:"mediaId"`
			VideoName   string `json:"videoName"`
		}
		if err := httpx.Parse(r, &req); err != nil || req.CatalogueID == 0 {
			response.Fail(w, r, "参数错误")
			return
		}
		svcCtx.DB.Model(&model.Catalogue{}).Where("id = ? AND course_id = ?", req.CatalogueID, courseId).
			Updates(map[string]interface{}{"media_id": req.MediaID, "video_name": req.VideoName})
		response.Ok(w, r)
	}
}

// CataSaveDTO 章节保存（对齐 Java CataSaveDTO）
type CataSaveDTO struct {
	ID       int64         `json:"id"`
	Type     int           `json:"type"` // 1-章 2-节 3-测试
	Name     string        `json:"name"`
	Index    int           `json:"index"`
	Sections []CataSaveDTO `json:"sections"`
}

// SaveCatalogues 保存课程章节目录（POST /courses/catas/save/:id/:step）
func SaveCatalogues(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		courseId, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		if courseId == 0 {
			response.Fail(w, r, "无效的课程ID")
			return
		}
		var chapters []CataSaveDTO
		if err := httpx.Parse(r, &chapters); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}

		base := time.Now().UnixNano() / 1e6
		nextId := func() int64 { base++; return base }

		sectionCount := 0
		for i := range chapters {
			ch := &chapters[i]
			if ch.ID == 0 {
				ch.ID = nextId()
			}
			svcCtx.DB.Exec("INSERT INTO course_catalogue (id, name, course_id, type, parent_catalogue_id, c_index, deleted) VALUES (?, ?, ?, 1, 0, ?, 0) "+
				"ON DUPLICATE KEY UPDATE name = VALUES(name), c_index = VALUES(c_index), deleted = 0",
				ch.ID, ch.Name, courseId, i+1)

			for j := range ch.Sections {
				sec := &ch.Sections[j]
				if sec.ID == 0 {
					sec.ID = nextId()
				}
				sectionCount++
				svcCtx.DB.Exec("INSERT INTO course_catalogue (id, name, course_id, type, parent_catalogue_id, trailer, c_index, deleted) VALUES (?, ?, ?, ?, ?, ?, ?, 0) "+
					"ON DUPLICATE KEY UPDATE name = VALUES(name), parent_catalogue_id = VALUES(parent_catalogue_id), c_index = VALUES(c_index), deleted = 0",
					sec.ID, sec.Name, courseId, sec.Type, ch.ID, 0, j+1)
			}
		}

		svcCtx.DB.Exec("UPDATE course SET section_num = ? WHERE id = ?", sectionCount, courseId)
		response.Ok(w, r)
	}
}

// 确保 gorm 包被使用
var _ *gorm.DB
