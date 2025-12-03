package main

//程序主入口

import (
	"MyAPPFGO/api"
	"MyAPPFGO/config"
	"MyAPPFGO/dao"
	"github.com/gin-gonic/gin"
)

// MyAPP入口 注册接口+监听端口
func main() {
	//加载配置yaml
	config.InitConfig()
	//初始化Mysql
	dao.InitMySQL()
	//初始化Redis
	dao.InitRedis()
	//获取gin引擎
	r := gin.Default()
	//注册接口
	api.InitRouter(r)
	//监听端口
	r.Run(":8080")
}
