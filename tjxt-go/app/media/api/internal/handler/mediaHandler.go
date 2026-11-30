package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tjxt/common/core/response"
	pbCourse "tjxt/rpc/course"
	pbLearning "tjxt/rpc/learning"
	pbUser "tjxt/rpc/user"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// Deps 媒资 API 依赖（DB + 其它模块 RPC）
type Deps struct {
	DB          *gorm.DB
	CourseRpc   pbCourse.CourseServiceClient
	LearningRpc pbLearning.LearningServiceClient
	UserRpc     pbUser.UserServiceClient
}

// File 文件表
type File struct {
	ID        int64  `gorm:"column:id;primaryKey" json:"id"`
	Key       string `gorm:"column:key" json:"key"`
	Filename  string `gorm:"column:filename" json:"filename"`
	RequestID string `gorm:"column:request_id" json:"requestId"`
	Status    int    `gorm:"column:status" json:"status"`
	Platform  int    `gorm:"column:platform" json:"platform"`
}

func (File) TableName() string { return "file" }

// Media 媒资表
type Media struct {
	ID        int64   `gorm:"column:id;primaryKey" json:"id"`
	FileID    string  `gorm:"column:file_id" json:"fileId"`
	Filename  string  `gorm:"column:filename" json:"filename"`
	MediaUrl  string  `gorm:"column:media_url" json:"mediaUrl"`
	CoverUrl  string  `gorm:"column:cover_url" json:"coverUrl"`
	Duration  float64 `gorm:"column:duration" json:"duration"`
	RequestID string  `gorm:"column:request_id" json:"requestId"`
	Status    int     `gorm:"column:status" json:"status"`
	Size      int64   `gorm:"column:size" json:"size"`
	Creater   int64   `gorm:"column:creater" json:"creater"`
}

func (Media) TableName() string { return "media" }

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

// UploadFile 申请文件上传（生成文件记录与上传key）
func UploadFile(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Filename string `json:"filename"`
			Platform int    `json:"platform"`
		}
		httpx.Parse(r, &req)
		if req.Filename == "" {
			response.Fail(w, r, "文件名不能为空")
			return
		}
		if req.Platform == 0 {
			req.Platform = 2 // 默认阿里
		}

		key := fmt.Sprintf("upload/%d/%s", time.Now().UnixNano(), req.Filename)
		file := File{Key: key, Filename: req.Filename, Status: 1, Platform: req.Platform}
		if err := db.Create(&file).Error; err != nil {
			response.Fail(w, r, "创建文件记录失败")
			return
		}
		response.OkWithData(w, r, map[string]interface{}{
			"id":        file.ID,
			"key":       key,
			"uploadUrl": "https://oss.example.com/" + key,
		})
	}
}

// GetFileInfo 获取文件信息
func GetFileInfo(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		var file File
		if err := db.Where("id = ? AND deleted = 0", idStr).First(&file).Error; err != nil {
			response.Fail(w, r, "文件不存在")
			return
		}
		response.OkWithData(w, r, file)
	}
}

// DeleteFile 删除文件
func DeleteFile(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["id"], 10, 64)
		db.Model(&File{}).Where("id = ?", id).Update("deleted", 1)
		response.Ok(w, r)
	}
}

// ========== 媒资 ==========

// MediaPage 媒资分页，并补充引用次数(Course RPC)与创建人昵称(User RPC)
func MediaPage(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		query := deps.DB.Model(&Media{}).Where("deleted = 0")
		if name := r.URL.Query().Get("filename"); name != "" {
			query = query.Where("filename LIKE ?", "%"+name+"%")
		}
		var total int64
		query.Count(&total)
		var list []Media
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)

		ids := make([]int64, 0, len(list))
		creatorIds := make([]int64, 0, len(list))
		for _, m := range list {
			ids = append(ids, m.ID)
			if m.Creater > 0 {
				creatorIds = append(creatorIds, m.Creater)
			}
		}

		quoteMap := make(map[int64]int32)
		if deps.CourseRpc != nil && len(ids) > 0 {
			if resp, err := deps.CourseRpc.MediaUserInfo(r.Context(), &pbCourse.MediaIdsReq{MediaIds: ids}); err == nil {
				for _, it := range resp.Items {
					quoteMap[it.MediaId] = it.QuoteNum
				}
			}
		}
		nameMap := make(map[int64]string)
		if deps.UserRpc != nil && len(creatorIds) > 0 {
			if resp, err := deps.UserRpc.QueryUserByIds(r.Context(), &pbUser.UserIdsReq{Ids: creatorIds}); err == nil {
				for _, u := range resp.Users {
					nameMap[u.Id] = u.Username
				}
			}
		}

		items := make([]map[string]interface{}, 0, len(list))
		for _, m := range list {
			items = append(items, map[string]interface{}{
				"id": m.ID, "fileId": m.FileID, "filename": m.Filename, "mediaUrl": m.MediaUrl,
				"coverUrl": m.CoverUrl, "duration": m.Duration, "requestId": m.RequestID,
				"status": m.Status, "size": m.Size, "creater": m.Creater,
				"useTimes": quoteMap[m.ID], "createrName": nameMap[m.Creater],
			})
		}
		response.OkPage(w, r, total, pages, items)
	}
}

// SaveMedia 保存媒资
func SaveMedia(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var m Media
		if err := httpx.Parse(r, &m); err != nil {
			response.Fail(w, r, "参数错误")
			return
		}
		if m.Status == 0 {
			m.Status = 2
		}
		if err := db.Create(&m).Error; err != nil {
			response.Fail(w, r, "保存失败")
			return
		}
		response.OkWithData(w, r, map[string]int64{"id": m.ID})
	}
}

// MediaUploadSignature 上传签名（模拟）
func MediaUploadSignature(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.OkWithData(w, r, map[string]interface{}{
			"uploadUrl": "https://oss.example.com/upload",
			"signature": "mock-signature",
			"expire":    time.Now().Add(time.Hour).Unix(),
		})
	}
}

// MediaPlaySignature 播放签名（对齐 Java：Course.sectionInfo + Learning.isLessonValid）
func MediaPlaySignature(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sectionId, _ := strconv.ParseInt(r.URL.Query().Get("sectionId"), 10, 64)
		if sectionId == 0 || deps.CourseRpc == nil {
			response.Fail(w, r, "参数错误")
			return
		}

		section, err := deps.CourseRpc.SectionInfo(r.Context(), &pbCourse.SectionIdReq{Id: sectionId})
		if err != nil {
			response.Fail(w, r, "课时不存在")
			return
		}

		// 是否已购买该课程
		valid := false
		if deps.LearningRpc != nil {
			if v, err := deps.LearningRpc.IsLessonValid(r.Context(), &pbLearning.CourseIdReq{CourseId: section.CourseId}); err == nil && v.LessonId > 0 {
				valid = true
			}
		}
		if !valid && !section.Trailer {
			response.Fail(w, r, "该课程未购买，无法播放")
			return
		}

		var media Media
		if err := deps.DB.Where("id = ? AND deleted = 0", section.MediaId).First(&media).Error; err != nil {
			response.Fail(w, r, "媒资不存在")
			return
		}

		result := map[string]interface{}{
			"fileId":    media.FileID,
			"signature": "mock-signature",
			"playUrl":   fmt.Sprintf("https://vod.example.com/play/%d", media.ID),
		}
		if !valid {
			result["freeDuration"] = section.FreeDuration
		}
		response.OkWithData(w, r, result)
	}
}

// MediaPreviewSignature 预览签名（管理端，根据 mediaId）
func MediaPreviewSignature(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mediaId, _ := strconv.ParseInt(r.URL.Query().Get("mediaId"), 10, 64)
		var media Media
		if err := deps.DB.Where("id = ? AND deleted = 0", mediaId).First(&media).Error; err != nil {
			response.Fail(w, r, "媒资不存在")
			return
		}
		response.OkWithData(w, r, map[string]interface{}{
			"fileId":     media.FileID,
			"signature":  "mock-signature",
			"previewUrl": fmt.Sprintf("https://vod.example.com/preview/%d", media.ID),
		})
	}
}

// DeleteMedia 删除媒资
func DeleteMedia(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(pathvar.Vars(r)["mediaId"], 10, 64)
		db.Model(&Media{}).Where("id = ?", id).Update("deleted", 1)
		response.Ok(w, r)
	}
}

// BatchDeleteMedia 批量删除媒资
func BatchDeleteMedia(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idsStr := r.URL.Query().Get("ids")
		if idsStr == "" {
			response.Fail(w, r, "参数错误")
			return
		}
		parts := strings.Split(idsStr, ",")
		ids := make([]int64, 0, len(parts))
		for _, p := range parts {
			if id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			db.Model(&Media{}).Where("id IN ?", ids).Update("deleted", 1)
		}
		response.Ok(w, r)
	}
}
