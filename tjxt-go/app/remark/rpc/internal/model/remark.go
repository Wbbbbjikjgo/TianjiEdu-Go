package model

// LikedRecord 点赞记录表
type LikedRecord struct {
	ID      int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID  int64  `gorm:"column:user_id" json:"userId"`
	BizID   int64  `gorm:"column:biz_id" json:"bizId"`
	BizType string `gorm:"column:biz_type" json:"bizType"`
}

func (LikedRecord) TableName() string {
	return "liked_record"
}
