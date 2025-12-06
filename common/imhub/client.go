package imhub

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
)

// 客户端连接
type Client struct {
	Hub    *HubManage
	Conn   *websocket.Conn
	Send   chan []byte //接收消息的  服务端向客户端发送消息
	UserId string
}
type Message struct {
	Type    string `json:"type"`
	From    string `json:"from"`
	To      string `json:"to"`
	Content string `json:"content"`
}

func (c *Client) WritePump() {
	//监听Send是否有信息，有信息发送给客户端
	//相当于是用户接收消息
	defer c.Conn.Close()
	for {
		msg, ok := <-c.Send
		if !ok {
			break
		}
		c.Conn.WriteMessage(websocket.TextMessage, msg)
	}
}
func (c *Client) ReadPump() {
	//Client Send Msg to Server
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
		//Unmarshal JSON Message
		var msg Message
		if err := json.Unmarshal(message, &msg); err == nil && msg.Type == "private" {
			fmt.Println("收到的消息:" + msg.Content)
			//Private chat mode
			c.Hub.PrivateMsg <- &msg
		} else if err == nil && msg.Type == "public" {
			//Public chat mode
			c.Hub.BroadCast <- &msg
		} else {
			//Something is wrong,Json Unmarshal failed
			continue
		}
	}
}
