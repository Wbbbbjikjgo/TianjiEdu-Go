package model

// Question 题目表
type Question struct {
	ID      int64  `gorm:"column:id;primaryKey" json:"id"`
	Name    string `gorm:"column:name" json:"name"`
	Type    int    `gorm:"column:type" json:"type"`
	Score   int    `gorm:"column:score" json:"score"`
	Creater int64  `gorm:"column:creater" json:"creater"`
}

func (Question) TableName() string {
	return "question"
}

// QuestionBiz 题目业务关联表
type QuestionBiz struct {
	ID         int64 `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	BizID      int64 `gorm:"column:biz_id" json:"bizId"`
	QuestionID int64 `gorm:"column:question_id" json:"questionId"`
}

func (QuestionBiz) TableName() string {
	return "question_biz"
}

// QuestionDetail 题目详情表
type QuestionDetail struct {
	ID     int64  `gorm:"column:id;primaryKey" json:"id"`
	Answer string `gorm:"column:answer" json:"answer"`
}

func (QuestionDetail) TableName() string {
	return "question_detail"
}
