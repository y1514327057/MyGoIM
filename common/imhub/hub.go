package imhub

import (
	"encoding/json"
	"fmt"
)

// 连接管理器
type HubManage struct {
	Connections map[string]*Client
	BroadCast   chan *Message
	Register    chan *Client
	Unregister  chan *Client
	PrivateMsg  chan *Message
}
type UserInfo struct {
	UserId string
	Client *Client
}

// 监听
func (h *HubManage) Run() {
	//无限循环监听是否 有客户端连接
	for {
		select {
		case client := <-h.Register:
			//请求连接
			h.Connections[client.UserId] = client
			//打印上线信息
			fmt.Println("User:" + client.UserId + " Joined")
			//打印当前用户合集
			fmt.Println("====================")
			fmt.Println("当前用户:", func() []string {
				users := make([]string, 0, len(h.Connections))
				for k, _ := range h.Connections {
					users = append(users, k)
				}
				return users
			}())
		case client := <-h.Unregister:
			//解除连接
			if _, ok := h.Connections[client.UserId]; ok {
				delete(h.Connections, client.UserId)
			}
			//关闭当前客户端的Send chanel
			close(client.Send)
			fmt.Println(client.UserId + " Left")
		case msg := <-h.BroadCast:
			b, err := json.Marshal(msg)
			if err != nil {
				fmt.Println("Json marshal Error")
			}
			//遍历现在在线的用户？或者是所有用户,向他们的接受信息通道中发送消息
			for _, client := range h.Connections {
				select {
				//The Server Send Msg to Client
				case client.Send <- b:
				default:
					//慢客户端保护 直接T出
					close(client.Send)
					delete(h.Connections, client.UserId)
					//作为保险
					client.Conn.Close()
				}
			}
		case message := <-h.PrivateMsg:
			p, err := json.Marshal(message)
			fmt.Println("Private P val:", p)
			if err != nil {
				fmt.Println("Json marshal Error")
			}
			//得到私聊管道
			if target, ok := h.Connections[message.To]; ok {
				//说明要发送的用户在线
				target.Send <- p
			}
		}
	}
}
