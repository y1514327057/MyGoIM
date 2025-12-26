package imhub

import (
	"MyAPPFGO/enum"
	"encoding/json"
	"github.com/gorilla/websocket"
	"log"
	"sync"
)

// 客户端连接
type Client struct {
	Hub    *HubManage
	Conn   *websocket.Conn
	Send   chan []byte //接收消息的  服务端向客户端发送消息
	UserId int
	//sync once
	once sync.Once
}
type Message struct {
	RouteType string `json:"route_type"` //private/public/system/group
	MsgType   string `json:"msg_type" `  //text/image/video/file
	From      int    `json:"from" `      //Who send this msg
	To        int    `json:"to" `        //Who recive the msg
	GroupId   int    `json:"group_id"`   //Which group to send
	Content   string `json:"content" `
	CreateAt  int64  `json:"create_at" ` //CreateTime

	UserName  string `json:"username"  ` //Send Msg User
	AvatarUrl string `json:"avatar_url" `

	ClientMsgId int64              `json:"client_msg_id" gorm:"-"`
	MsgId       int64              `json:"msg_id"`
	Status      enum.MessageStauts `json:"status" gorm:"-"`
	//冗余字段
	GroupRole int `json:"group_role" ` //0群主 1管理员 2群友
}

func (c *Client) WritePump() {
	//监听Send信息，信息发送->客户端
	defer c.Close()
	for {
		msg, ok := <-c.Send
		if !ok {
			break
		}
		if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			break
		}
	}
}

func (c *Client) ReadPump() {
	//Client Send Msg to Server
	defer c.Close()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
		//Unmarshal JSON Message   []byte -> struct
		var msg Message
		err = json.Unmarshal(message, &msg)
		if err != nil {
			break
		}
		//Deal Msg
		switch msg.RouteType {
		case "private":
			c.Hub.PrivateMsg <- &msg
		case "public":
			c.Hub.BroadCast <- &msg
		case "group":
			c.Hub.Group <- &msg
		case "system":
			c.Hub.System <- &msg
		default:
			log.Printf("UnKnow RouteType:%s", msg.RouteType)
		}
	}
}
func (c *Client) Close() {
	c.once.Do(func() {
		c.Hub.Unregister <- c
	})
}
