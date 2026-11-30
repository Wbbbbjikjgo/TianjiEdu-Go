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

// Course 课程（来自 tj_course.course）
type Course struct {
	ID            int64  `gorm:"column:id;primaryKey" json:"id"`
	Name          string `gorm:"column:name" json:"name"`
	CourseType    int    `gorm:"column:course_type" json:"courseType"`
	CoverUrl      string `gorm:"column:cover_url" json:"coverUrl"`
	FirstCateId   int64  `gorm:"column:first_cate_id" json:"firstCateId"`
	SecondCateId  int64  `gorm:"column:second_cate_id" json:"secondCateId"`
	ThirdCateId   int64  `gorm:"column:third_cate_id" json:"thirdCateId"`
	Free          int    `gorm:"column:free" json:"free"`
	Price         int    `gorm:"column:price" json:"price"`
	Score         int    `gorm:"column:score" json:"score"`
	SectionNum    int    `gorm:"column:section_num" json:"sectionNum"`
	MediaDuration int    `gorm:"column:media_duration" json:"mediaDuration"`
}

func (Course) TableName() string { return "tj_course.course" }

// Interest 用户兴趣
type Interest struct {
	ID        int64  `gorm:"column:id;primaryKey" json:"id"`
	Interests string `gorm:"column:interests" json:"interests"`
}

func (Interest) TableName() string { return "interests" }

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

// CoursePortal 课程搜索门户（分页 + 关键词 + 排序）
func CoursePortal(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		query := db.Table("tj_course.course").Where("deleted = 0 AND status = 2")

		if keyword := r.URL.Query().Get("keyword"); keyword != "" {
			query = query.Where("name LIKE ?", "%"+keyword+"%")
		}
		if cate := r.URL.Query().Get("category"); cate != "" {
			query = query.Where("first_cate_id = ? OR second_cate_id = ? OR third_cate_id = ?", cate, cate, cate)
		}
		if free := r.URL.Query().Get("free"); free == "true" {
			query = query.Where("free = 1")
		}

		sortBy := r.URL.Query().Get("sortBy")
		switch sortBy {
		case "new":
			query = query.Order("create_time DESC")
		case "hot":
			query = query.Order("section_num DESC")
		default:
			query = query.Order("score DESC")
		}

		var total int64
		query.Count(&total)
		var list []Course
		query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
	}
}

// CourseByName 按名称搜索课程ID
func CourseByName(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		keyword := r.URL.Query().Get("keyword")
		var ids []int64
		if keyword != "" {
			db.Table("tj_course.course").
				Where("name LIKE ? AND deleted = 0 AND status = 2", "%"+keyword+"%").
				Pluck("id", &ids)
		}
		if ids == nil {
			ids = []int64{}
		}
		response.OkWithData(w, r, ids)
	}
}

// CourseUp 上架课程到索引（此处直接返回成功）
func CourseUp(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.Ok(w, r)
	}
}

// CourseDown 下架课程索引（此处直接返回成功）
func CourseDown(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.Ok(w, r)
	}
}

// ========== 兴趣 ==========

// SaveInterests 保存用户兴趣
func SaveInterests(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Interests []string `json:"interests"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		userId := currentUserId(r)
		val := strings.Join(req.Interests, ",")

		var count int64
		db.Model(&Interest{}).Where("id = ?", userId).Count(&count)
		if count > 0 {
			db.Model(&Interest{}).Where("id = ?", userId).Update("interests", val)
		} else {
			db.Create(&Interest{ID: userId, Interests: val})
		}
		response.Ok(w, r)
	}
}

// GetInterests 查询用户兴趣
func GetInterests(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userId := currentUserId(r)
		var interest Interest
		if err := db.Where("id = ?", userId).First(&interest).Error; err != nil {
			response.OkWithData(w, r, []string{})
			return
		}
		if interest.Interests == "" {
			response.OkWithData(w, r, []string{})
			return
		}
		response.OkWithData(w, r, strings.Split(interest.Interests, ","))
	}
}

// CoursesByInterest 根据用户兴趣推荐课程
func CoursesByInterest(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		var interest Interest
		if err := db.Where("id = ?", id).First(&interest).Error; err != nil || interest.Interests == "" {
			response.OkWithData(w, r, []Course{})
			return
		}
		ids := strings.Split(interest.Interests, ",")
		var list []Course
		db.Table("tj_course.course").
			Where("deleted = 0 AND status = 2 AND (first_cate_id IN ? OR second_cate_id IN ? OR third_cate_id IN ?)", ids, ids, ids).
			Order("score DESC").Limit(10).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// ========== 推荐 ==========

// RecommendBest 精品推荐（评分最高）
func RecommendBest(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []Course
		db.Table("tj_course.course").Where("deleted = 0 AND status = 2").Order("score DESC").Limit(10).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// RecommendNew 新课推荐
func RecommendNew(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []Course
		db.Table("tj_course.course").Where("deleted = 0 AND status = 2").Order("create_time DESC").Limit(10).Find(&list)
		response.OkWithData(w, r, list)
	}
}

// RecommendFree 免费课程推荐
func RecommendFree(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var list []Course
		db.Table("tj_course.course").Where("deleted = 0 AND status = 2 AND free = 1").Order("score DESC").Limit(10).Find(&list)
		response.OkWithData(w, r, list)
	}
}
