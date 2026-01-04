package imhub

import (
	"MyAPPFGO/common/util"
	"MyAPPFGO/dao"
	"MyAPPFGO/enum"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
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
	MsgType   string `json:"msg_type"`   //text/image/video/file
	From      int    `json:"from"`       //Who send this msg
	To        int    `json:"to"`         //Who recive the msg
	GroupId   int    `json:"group_id"`   //Which group to send
	Content   string `json:"content"`
	CreateAt  int64  `json:"create_at"` //CreateTime
	UserName  string `json:"user_name"` //Send Msg User
	AvatarUrl string `json:"avatar_url"`

	Type        string             `json:"type" gorm:"-"` //普通消息 还是 ACK  chat/ack
	ClientMsgId int64              `json:"client_msg_id"`
	MsgId       int64              `json:"msg_id"`
	Status      enum.MessageStauts `json:"status"`
	//冗余字段
	GroupRole int `json:"group_role"` //0群主 1管理员 2群友
}
type AckMessage struct {
	Type        string             `json:"type"`
	ClientMsgId int64              `json:"client_msg_id"`
	MsgId       int64              `json:"msg_id"`
	MsgStatus   enum.MessageStauts `json:"msg_status"`
	From        int                `json:"from"`
	To          int                `json:"to"`
}

func (c *Client) WritePump() {
	//监听Send信息，信息发送->客户端
	defer c.Close()
	for {
		msg, ok := <-c.Send
		if !ok {
			fmt.Printf("Write Pump Error")
			break
		}
		if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Println("WriteMessage Error")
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
		//Printf Origin Message
		fmt.Printf(">>>JSON: %s\n", string(message))
		//Unmarshal JSON Message   []byte -> struct
		var msg Message
		err = json.Unmarshal(message, &msg)
		if err != nil {
			continue
		}
		if msg.Type == "chat" {
			//GenerateId for msg
			msg.MsgId = util.GenerateMsgId()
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
		} else if msg.Type == "ack" {
			//Receiver Send ACK to Sender
			from, to := msg.From, msg.To
			if from > to {
				from, to = to, from
			}
			conversationId := "p:" + strconv.Itoa(from) + "_" + strconv.Itoa(to)
			conversationRedis, err := dao.RDB.Get(context.TODO(), "active:"+strconv.Itoa(msg.From)).Result()
			if err != nil && err == redis.Nil {
				log.Println("No Key was Found")
			} else if err != nil && err != redis.Nil {
				log.Printf("Redis Error (ACK Response): %v", err)
			}
			ack := &AckMessage{
				ClientMsgId: msg.ClientMsgId,
				MsgId:       msg.MsgId,
				From:        msg.To,
				To:          msg.From,
			}
			if conversationRedis == conversationId {
				ack.MsgStatus = enum.MsgStatusRead
			} else {
				ack.MsgStatus = enum.MsgStatusDelivered
			}
			//非阻塞异步发送
			select {
			case c.Hub.Ack <- ack:
			default:
				go func(a *AckMessage) {
					c.Hub.Ack <- a
				}(ack)
			}
		} else {
			log.Printf("Unknow msg.Type:%s", msg.Type)
		}
	}
}
func (c *Client) Close() {
	c.once.Do(func() {
		c.Hub.Unregister <- c
	})
}
