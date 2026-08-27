package model

import "time"

// User 用户表（对齐Java的 User.java）
type User struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"`
	Username   string    `gorm:"column:username" json:"username"`
	CellPhone  string    `gorm:"column:cell_phone" json:"cellPhone"`
	Password   string    `gorm:"column:password" json:"-"`
	Status     int       `gorm:"column:status" json:"status"`
	Type       int       `gorm:"column:type" json:"type"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
	Creater    int64     `gorm:"column:creater" json:"creater"`
	Updater    int64     `gorm:"column:updater" json:"updater"`
}

func (User) TableName() string {
	return "user"
}

// UserDetail 用户详情表（对齐Java的 UserDetail.java）
type UserDetail struct {
	ID         int64     `gorm:"column:id;primaryKey" json:"id"`
	Type       int       `gorm:"column:type" json:"type"`
	Name       string    `gorm:"column:name" json:"name"`
	Gender     int       `gorm:"column:gender" json:"gender"`
	Icon       string    `gorm:"column:icon" json:"icon"`
	Email      string    `gorm:"column:email" json:"email"`
	QQ         string    `gorm:"column:qq" json:"qq"`
	Birthday   *string   `gorm:"column:birthday" json:"birthday"`
	Job        string    `gorm:"column:job" json:"job"`
	Province   string    `gorm:"column:province" json:"province"`
	City       string    `gorm:"column:city" json:"city"`
	District   string    `gorm:"column:district" json:"district"`
	Intro      string    `gorm:"column:intro" json:"intro"`
	Photo      string    `gorm:"column:photo" json:"photo"`
	RoleID     *int64    `gorm:"column:role_id" json:"roleId"`
	CreateTime time.Time `gorm:"column:create_time" json:"createTime"`
	UpdateTime time.Time `gorm:"column:update_time" json:"updateTime"`
	Creater    int64     `gorm:"column:creater" json:"creater"`
	Updater    int64     `gorm:"column:updater" json:"updater"`
	DepID      *int64    `gorm:"column:dep_id" json:"depId"`
}

func (UserDetail) TableName() string {
	return "user_detail"
}
