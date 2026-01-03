package main

//程序主入口

import (
	"MyAPPFGO/api"
	"MyAPPFGO/api/handler/userinfohandler"
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/config"
	"MyAPPFGO/dao"
	"MyAPPFGO/event"
	"MyAPPFGO/global"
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
	//Close GRPC
	defer service.CloseSearchConnection()
	hub := newHub()
	userhandler := userinfohandler.NewUserHandler(hub)
	app := &global.App{
		Hub:      hub,
		Uhandler: userhandler,
	}
	//启动事件监听 如果有人发布了refresh 就去执行这个RefreshHandler
	event.EventBus.Subscribe("refresh", event.RefreshHandler(hub))
	//启动连接管理器Hub
	go hub.Run()
	//获取gin引擎
	r := gin.Default()
	//注册接口
	api.InitRouter(r, app)
	//监听端口
	r.Run(":8080")
}
func newHub() *imhub.HubManage {
	hub := &imhub.HubManage{
		Connections: make(map[int]*imhub.Client),
		Register:    make(chan *imhub.Client, 32),
		Unregister:  make(chan *imhub.Client, 32),
		BroadCast:   make(chan *imhub.Message),
		PrivateMsg:  make(chan *imhub.Message, 1024),
		Group:       make(chan *imhub.Message, 1024),
		Ack:         make(chan *imhub.AckMessage, 512),
	}
	hub.GetGroupMemberIDs = service.GroupService.GetGroupIds
	return hub
}
