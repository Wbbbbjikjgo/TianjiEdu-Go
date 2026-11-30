package handler

import (
	"net/http"
	"time"

	"tjxt/common/core/response"

	"gorm.io/gorm"
)

// GetBoardData 获取看板数据
func GetBoardData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var userCount, courseCount, orderCount int64
		db.Raw("SELECT COUNT(*) FROM tj_user.user").Scan(&userCount)
		db.Raw("SELECT COUNT(*) FROM tj_course.course WHERE deleted = 0").Scan(&courseCount)
		db.Raw("SELECT COUNT(*) FROM tj_trade.`order`").Scan(&orderCount)

		response.OkWithData(w, r, map[string]interface{}{
			"userCount":   userCount,
			"courseCount": courseCount,
			"orderCount":  orderCount,
		})
	}
}

// SetBoardData 设置/刷新看板数据
func SetBoardData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		GetBoardData(db)(w, r)
	}
}

// GetTop10 获取课程TOP10（按评分）
func GetTop10(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		type Course struct {
			ID    int64  `gorm:"column:id" json:"id"`
			Name  string `gorm:"column:name" json:"name"`
			Score int    `gorm:"column:score" json:"score"`
		}
		var list []Course
		db.Raw("SELECT id, name, score FROM tj_course.course WHERE deleted = 0 AND status = 2 ORDER BY score DESC LIMIT 10").Scan(&list)
		response.OkWithData(w, r, list)
	}
}

// SetTop10 设置/刷新TOP10
func SetTop10(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		GetTop10(db)(w, r)
	}
}

// GetTodayData 获取今日数据
func GetTodayData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

		var newUsers, newOrders, newCourses int64
		db.Raw("SELECT COUNT(*) FROM tj_user.user WHERE create_time >= ?", start).Scan(&newUsers)
		db.Raw("SELECT COUNT(*) FROM tj_trade.`order` WHERE create_time >= ?", start).Scan(&newOrders)
		db.Raw("SELECT COUNT(*) FROM tj_course.course WHERE deleted = 0 AND create_time >= ?", start).Scan(&newCourses)

		response.OkWithData(w, r, map[string]interface{}{
			"newUsers":   newUsers,
			"newOrders":  newOrders,
			"newCourses": newCourses,
		})
	}
}

// SetTodayData 设置/刷新今日数据
func SetTodayData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		GetTodayData(db)(w, r)
	}
}
