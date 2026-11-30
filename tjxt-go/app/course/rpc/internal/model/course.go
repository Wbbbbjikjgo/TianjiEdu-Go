package model

// Course 课程表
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
	Status        int    `gorm:"column:status" json:"status"`
	Score         int    `gorm:"column:score" json:"score"`
	MediaDuration int    `gorm:"column:media_duration" json:"mediaDuration"`
	SectionNum    int    `gorm:"column:section_num" json:"sectionNum"`
	Deleted       int    `gorm:"column:deleted" json:"-"`
}

func (Course) TableName() string {
	return "course"
}

// Category 课程分类表
type Category struct {
	ID       int64  `gorm:"column:id;primaryKey" json:"id"`
	Name     string `gorm:"column:name" json:"name"`
	ParentID int64  `gorm:"column:parent_id" json:"parentId"`
	Level    int    `gorm:"column:level" json:"level"`
	Status   int    `gorm:"column:status" json:"status"`
	Deleted  int    `gorm:"column:deleted" json:"-"`
}

func (Category) TableName() string {
	return "category"
}

// Catalogue 课程目录表
type Catalogue struct {
	ID                int64  `gorm:"column:id;primaryKey" json:"id"`
	Name              string `gorm:"column:name" json:"name"`
	Type              int    `gorm:"column:type" json:"type"`
	CourseID          int64  `gorm:"column:course_id" json:"courseId"`
	ParentCatalogueID int64  `gorm:"column:parent_catalogue_id" json:"parentCatalogueId"`
	Trailer           int    `gorm:"column:trailer" json:"trailer"`
	MediaID           *int64 `gorm:"column:media_id" json:"mediaId"`
	MediaDuration     int    `gorm:"column:media_duration" json:"mediaDuration"`
	CIndex            int    `gorm:"column:c_index" json:"cIndex"`
	Deleted           int    `gorm:"column:deleted" json:"-"`
}

func (Catalogue) TableName() string {
	return "course_catalogue"
}

// CourseTeacher 课程教师关联表
type CourseTeacher struct {
	ID        int64 `gorm:"column:id;primaryKey" json:"id"`
	CourseID  int64 `gorm:"column:course_id" json:"courseId"`
	TeacherID int64 `gorm:"column:teacher_id" json:"teacherId"`
	Deleted   int   `gorm:"column:deleted" json:"-"`
}

func (CourseTeacher) TableName() string {
	return "course_teacher"
}

// Subject 题目表
type Subject struct {
	ID      int64  `gorm:"column:id;primaryKey" json:"id"`
	Name    string `gorm:"column:name" json:"name"`
	Score   int    `gorm:"column:score" json:"score"`
	Deleted int    `gorm:"column:deleted" json:"-"`
}

func (Subject) TableName() string {
	return "subject"
}

// CourseContent 课程内容表
type CourseContent struct {
	ID              int64  `gorm:"column:id;primaryKey" json:"id"`
	CourseIntroduce string `gorm:"column:course_introduce" json:"courseIntroduce"`
	Deleted         int    `gorm:"column:deleted" json:"-"`
}

func (CourseContent) TableName() string {
	return "course_content"
}
