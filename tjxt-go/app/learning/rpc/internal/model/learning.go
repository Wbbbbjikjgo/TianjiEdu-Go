package model

// LearningLesson 学生课程表
type LearningLesson struct {
	ID              int64  `gorm:"column:id;primaryKey" json:"id"`
	UserID          int64  `gorm:"column:user_id" json:"userId"`
	CourseID        int64  `gorm:"column:course_id" json:"courseId"`
	Status          int    `gorm:"column:status" json:"status"`
	LearnedSections int    `gorm:"column:learned_sections" json:"learnedSections"`
	LatestSectionID *int64 `gorm:"column:latest_section_id" json:"latestSectionId"`
}

func (LearningLesson) TableName() string {
	return "learning_lesson"
}

// LearningRecord 学习记录表
type LearningRecord struct {
	ID        int64 `gorm:"column:id;primaryKey" json:"id"`
	LessonID  int64 `gorm:"column:lesson_id" json:"lessonId"`
	SectionID int64 `gorm:"column:section_id" json:"sectionId"`
	UserID    int64 `gorm:"column:user_id" json:"userId"`
	Moment    int   `gorm:"column:moment" json:"moment"`
	Finished  int   `gorm:"column:finished" json:"finished"`
}

func (LearningRecord) TableName() string {
	return "learning_record"
}
