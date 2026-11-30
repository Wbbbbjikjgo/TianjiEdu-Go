package model

// Role 角色表
type Role struct {
	ID   int64  `gorm:"column:id;primaryKey" json:"id"`
	Code string `gorm:"column:code" json:"code"`
	Name string `gorm:"column:name" json:"name"`
}

func (Role) TableName() string {
	return "role"
}

// Privilege 权限表
type Privilege struct {
	ID    int64  `gorm:"column:id;primaryKey" json:"id"`
	URI   string `gorm:"column:uri" json:"uri"`
	Intro string `gorm:"column:intro" json:"intro"`
}

func (Privilege) TableName() string {
	return "privilege"
}
