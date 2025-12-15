package main

//程序主入口

import (
	"MyAPPFGO/api"
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/config"
	"MyAPPFGO/dao"
	"MyAPPFGO/service"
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
	//初始化Mongo
	dao.InitMongo()
	hub := &imhub.HubManage{
		Connections: make(map[int]*imhub.Client),
		Register:    make(chan *imhub.Client),
		Unregister:  make(chan *imhub.Client),
		BroadCast:   make(chan *imhub.Message),
		PrivateMsg:  make(chan *imhub.Message),
		Group:       make(chan *imhub.Message),
	}
	hub.GetGroupMemberIDs = service.GroupService.GetGroupIds
	//启动连接管理器Hub
	go hub.Run()
	//获取gin引擎
	r := gin.Default()
	//注册接口
	api.InitRouter(r, hub)
	//监听端口
	r.Run(":8080")
}
