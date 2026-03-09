package main

//程序主入口

import (
	"MyAPPFGO/api"
	"MyAPPFGO/api/handler/userinfohandler"
	"MyAPPFGO/common/etcd"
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
	config.InitConfig()
	dao.InitMySQL()
	dao.InitRedis()
	dao.InitMongo()
	//服务注册
	registry, err := etcd.NewServiceRegister(
		[]string{"47.105.117.129:2379"},
		"/im/service/chat-node-1",
		"127.0.0.1:8080",
		10)
	if err != nil {
		panic(err)
	}
	if registry == nil {
		panic("注册失败")
	}
	defer registry.Close()
	hub := newHub()
	//实现了一个依赖注入
	userhandler := userinfohandler.NewUserHandler(hub)
	app := &global.App{
		Hub:      hub,
		Uhandler: userhandler,
	}
	//启动事件监听 如果有人发布了refresh 就去执行这个RefreshHandler
	event.EventBus.Subscribe("refresh", event.RefreshHandler(hub))
	go hub.Run()
	r := gin.Default()
	api.InitRouter(r, app)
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
