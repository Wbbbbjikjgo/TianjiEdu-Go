package svc

import (
	"tjxt/app/auth/api/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB // tj_auth 数据库
	UserDB *gorm.DB // tj_user 数据库
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.MySQL.DataSource), &gorm.Config{})
	if err != nil {
		panic("MySQL连接失败: " + err.Error())
	}
	userDB, err := gorm.Open(mysql.Open(c.UserDB.DataSource), &gorm.Config{})
	if err != nil {
		panic("UserDB连接失败: " + err.Error())
	}
	return &ServiceContext{Config: c, DB: db, UserDB: userDB}
}
