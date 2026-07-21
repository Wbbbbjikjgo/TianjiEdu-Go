package handler

import (
	"net/http"

	"tjxt/common/core/response"

	"gorm.io/gorm"
)

// GetBoardData 获取看板数据
func GetBoardData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 统计用户数、课程数、订单数等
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

// GetTop10 获取TOP10数据
func GetTop10(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.OkWithData(w, r, []interface{}{})
	}
}

// GetTodayData 获取今日数据
func GetTodayData(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.OkWithData(w, r, map[string]interface{}{})
	}
}
