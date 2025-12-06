package main

//程序主入口

import (
	"MyAPPFGO/api"
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/config"
	"MyAPPFGO/dao"
	"github.com/gin-gonic/gin"
)

// 创建hub连接管理器
// 记得注册
var hub = &imhub.HubManage{
	Connections: make(map[string]*imhub.Client),
	BroadCast:   make(chan *imhub.Message),
	Register:    make(chan *imhub.Client),
	Unregister:  make(chan *imhub.Client),
	PrivateMsg:  make(chan *imhub.Message),
}

// MyAPP入口 注册接口+监听端口
func main() {
	//启动连接管理器Hub
	go hub.Run()
	//加载配置yaml
	config.InitConfig()
	//初始化Mysql
	dao.InitMySQL()
	//初始化Redis
	dao.InitRedis()
	//获取gin引擎
	r := gin.Default()
	//注册接口
	api.InitRouter(r, hub)
	//监听端口
	r.Run(":8080")
}
