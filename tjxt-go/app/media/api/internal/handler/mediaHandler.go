package handler

import (
	"net/http"

	"tjxt/common/core/response"

	"github.com/zeromicro/go-zero/rest/pathvar"
	"gorm.io/gorm"
)

// File 文件表
type File struct {
	ID   int64  `gorm:"column:id;primaryKey" json:"id"`
	URL  string `gorm:"column:url" json:"url"`
	Type string `gorm:"column:type" json:"type"`
	Name string `gorm:"column:name" json:"name"`
	Size int64  `gorm:"column:size" json:"size"`
}

func (File) TableName() string { return "file" }

// UploadFile 上传文件（模拟，实际对接OSS）
func UploadFile(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 实际项目中这里对接阿里云OSS
		response.OkWithData(w, r, map[string]string{"url": "https://oss.example.com/file.jpg"})
	}
}

// GetFileInfo 获取文件信息
func GetFileInfo(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := pathvar.Vars(r)["id"]
		var file File
		if err := db.Where("id = ?", idStr).First(&file).Error; err != nil {
			response.Fail(w, r, "文件不存在")
			return
		}
		response.OkWithData(w, r, file)
	}
}
