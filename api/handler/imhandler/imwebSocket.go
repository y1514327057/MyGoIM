package imhandler

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/middleware"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"net/http"
	"strconv"
)

// 处理将 HTTP请求转换成WebSocket长连接
var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	//跨域检查？
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ServeWs(hub *imhub.HubManage, c *gin.Context) {
	userIdVal, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
		return
	}
	userId := userIdVal.(int)
	userIdstr := strconv.Itoa(userId)
	//将HTTP请求转换成WebSocket长连接
	conn, err := Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "WebSocket Wron",
		})
		return
	}
	client := &imhub.Client{
		Hub:    hub,
		Send:   make(chan []byte, 256),
		Conn:   conn,
		UserId: userIdstr,
	}
	//注册到Hub中
	client.Hub.Register <- client
	fmt.Println("Connect Success")
	//开启client的读写协程
	go client.WritePump()
	go client.ReadPump()
}
