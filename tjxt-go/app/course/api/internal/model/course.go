package model

import "time"

// Course 课程表（对齐Java的 Course.java）
type Course struct {
	ID                 int64      `gorm:"column:id;primaryKey" json:"id"`
	Name               string     `gorm:"column:name" json:"name"`
	CourseType         int        `gorm:"column:course_type" json:"courseType"`
	CoverUrl           string     `gorm:"column:cover_url" json:"coverUrl"`
	FirstCateId        int64      `gorm:"column:first_cate_id" json:"firstCateId"`
	SecondCateId       int64      `gorm:"column:second_cate_id" json:"secondCateId"`
	ThirdCateId        int64      `gorm:"column:third_cate_id" json:"thirdCateId"`
	Free               int        `gorm:"column:free" json:"free"`
	Price              int        `gorm:"column:price" json:"price"`
	TemplateType       int        `gorm:"column:template_type" json:"templateType"`
	TemplateUrl        string     `gorm:"column:template_url" json:"templateUrl"`
	Status             int        `gorm:"column:status" json:"status"`
	PurchaseStartTime  *time.Time `gorm:"column:purchase_start_time" json:"purchaseStartTime"`
	PurchaseEndTime    *time.Time `gorm:"column:purchase_end_time" json:"purchaseEndTime"`
	Step               int        `gorm:"column:step" json:"step"`
	Score              int        `gorm:"column:score" json:"score"`
	MediaDuration      int        `gorm:"column:media_duration" json:"mediaDuration"`
	ValidDuration      int        `gorm:"column:valid_duration" json:"validDuration"`
	SectionNum         int        `gorm:"column:section_num" json:"sectionNum"`
	DepID              int64      `gorm:"column:dep_id" json:"depId"`
	PublishTimes       int        `gorm:"column:publish_times" json:"publishTimes"`
	PublishTime        *time.Time `gorm:"column:publish_time" json:"publishTime"`
	CreateTime         time.Time  `gorm:"column:create_time" json:"createTime"`
	UpdateTime         time.Time  `gorm:"column:update_time" json:"updateTime"`
	Creater            int64      `gorm:"column:creater" json:"creater"`
	Updater            int64      `gorm:"column:updater" json:"updater"`
	Deleted            int        `gorm:"column:deleted" json:"-"`
}

func (Course) TableName() string {
	return "course"
}

// Category 课程分类表
type Category struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"`
	Name       string    `gorm:"column:name" json:"name"`
	ParentID   int64     `gorm:"column:parent_id" json:"parentId"`
	Level      int       `gorm:"column:level" json:"level"`
	Priority   int       `gorm:"column:priority" json:"priority"`
	Status     int       `gorm:"column:status" json:"status"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
	Creater    int64     `gorm:"column:creater" json:"creater"`
	Updater    int64     `gorm:"column:updater" json:"updater"`
	Deleted    int       `gorm:"column:deleted" json:"-"`
}

func (Category) TableName() string {
	return "category"
}

// Catalogue 章节目录表
type Catalogue struct {
	ID        int64     `gorm:"column:id;primaryKey" json:"id"`
	ParentID  int64     `gorm:"column:parent_id" json:"parentId"`
	CourseID  int64     `gorm:"column:course_id" json:"courseId"`
	Name      string    `gorm:"column:name" json:"name"`
	Order     int       `gorm:"column:order" json:"order"`
	Chapter   int       `gorm:"column:chapter" json:"chapter"`
	Section   int       `gorm:"column:section" json:"section"`
	Episode   int       `gorm:"column:episode" json:"episode"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
}

func (Catalogue) TableName() string {
	return "catalogue"
}

// CourseTeacher 课程教师关联表
type CourseTeacher struct {
	ID       int64 `gorm:"column:id;primaryKey" json:"id"`
	CourseID int64 `gorm:"column:course_id" json:"courseId"`
	TeacherID int64 `gorm:"column:teacher_id" json:"teacherId"`
}

func (CourseTeacher) TableName() string {
	return "course_teacher"
}
