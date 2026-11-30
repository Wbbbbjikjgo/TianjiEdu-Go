package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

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

// MediaPage 媒资分页
func MediaPage(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := pageParams(r)
		query := db.Model(&Media{}).Where("deleted = 0")
		if name := r.URL.Query().Get("filename"); name != "" {
			query = query.Where("filename LIKE ?", "%"+name+"%")
		}
		var total int64
		query.Count(&total)
		var list []Media
		query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&list)
		pages := (total + int64(pageSize) - 1) / int64(pageSize)
		response.OkPage(w, r, total, pages, list)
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

// MediaPlaySignature 播放签名（模拟）
func MediaPlaySignature(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("mediaId")
		response.OkWithData(w, r, map[string]string{
			"playUrl":   "https://vod.example.com/play/" + id,
			"signature": "mock-signature",
		})
	}
}

// MediaPreviewSignature 预览签名（模拟）
func MediaPreviewSignature(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("mediaId")
		response.OkWithData(w, r, map[string]string{
			"previewUrl": "https://vod.example.com/preview/" + id,
			"signature":  "mock-signature",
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
