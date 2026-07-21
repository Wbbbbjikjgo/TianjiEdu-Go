package handler

import (
	"net/http"
	"strconv"

	"tjxt/app/course/api/internal/svc"
	"tjxt/app/course/api/internal/model"
	"tjxt/common/core/response"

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
		if page < 1 { page = 1 }
		if pageSize < 1 { pageSize = 10 }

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

// 确保 gorm 包被使用
var _ *gorm.DB
