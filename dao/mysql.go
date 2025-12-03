package dao

import (
	"MyAPPFGO/config"
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 数据库
var DB *gorm.DB

func InitMySQL() {
	//读取配置
	c := config.Cfg.MySQL
	//拼接DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", c.User, c.Password, c.Host, c.Port, c.DB)
	//连接数据库
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("fail to connect mysql" + err.Error())
	}
	fmt.Println("Mysql connected successfully")
}
