package imhub

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/enum"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

//连接层
//协议层
//路由层

// 连接管理器
type HubManage struct {
	Connections map[int]*Client
	Register    chan *Client
	Unregister  chan *Client
	BroadCast   chan *Message
	PrivateMsg  chan *Message
	Group       chan *Message
	System      chan *Message
	//注入业务能力
	GetGroupMemberIDs func(groupId int) ([]int, error)
}
type WarningMsg struct {
	Type string
	Data string
	Code enum.CloseCode
}

func (h *HubManage) Run() {
	for {
		select {
		case client := <-h.Register:
			if oldClient, ok := h.Connections[client.UserId]; ok {
				//Find OldClient
				msg := WarningMsg{
					Type: "system",
					Data: "You have been logged out due to another login",
					Code: enum.CloseKickedByAnotherLogin,
				}
				data, _ := json.Marshal(msg)
				select {
				case oldClient.Send <- data:
				default:
				}
				oldClient.Close()
			}
			//Register For new Client
			h.Connections[client.UserId] = client
			fmt.Printf("User %v Joined", client.UserId)
			fmt.Println("当前用户:", func() []int {
				users := make([]int, 0, len(h.Connections))
				for k, _ := range h.Connections {
					users = append(users, k)
				}
				return users
			}())
		case client := <-h.Unregister:
			if _, ok := h.Connections[client.UserId]; ok {
				delete(h.Connections, client.UserId)
			}
			fmt.Printf("User %v Left", client.UserId)
		case msg := <-h.BroadCast:
			go h.saveMessage(msg)
			m, ok := h.marshalAndHandleError(msg, "BroadCast")
			if !ok {
				fmt.Println("Json Marshal Error(BroadCast)")
				return
			}
			for _, c := range h.Connections {
				select {
				case c.Send <- m:
				default:
					c.Close()
				}
			}
		case msg := <-h.PrivateMsg:
			go h.saveMessage(msg)
			m, ok := h.marshalAndHandleError(msg, "PrivateMsg")
			if !ok {
				fmt.Println("Json marshal Error(Private)")
				return
			}
			if target, ok := h.Connections[msg.To]; ok {
				select {
				case target.Send <- m:
				default:
					target.Close()
				}
			}
		case msg := <-h.Group:
			go h.saveMessage(msg)
			m, ok := h.marshalAndHandleError(msg, "Group")
			if !ok {
				fmt.Println("Json marshal Error(Group)")
				return
			}
			//遍历加入Group中的UserID
			groupIds, err := h.GetGroupMemberIDs(msg.GroupId)
			if err != nil {
				fmt.Println("Get GroupIds Error")
				return
			}
			for _, mate := range groupIds {
				if target, ok := h.Connections[mate]; ok {
					select {
					case target.Send <- m:
					default:
						target.Close()
					}
				}
			}
		case msg := <-h.System:
			go h.saveMessage(msg)
			_, ok := h.marshalAndHandleError(msg, "System")
			if !ok {
				fmt.Println("Json marshal Error(System)")
				return
			}
			break
		}
	}
}
func (h *HubManage) marshalAndHandleError(msg interface{}, tag string) ([]byte, bool) {
	m, err := json.Marshal(msg)
	if err != nil {
		fmt.Printf("Json MarShal Error" + tag)
		return nil, false
	}
	return m, true
}
func (h *HubManage) saveMessage(msg *Message) {
	msg.CreateAt = time.Now().Unix()
	_, err := dao.MessageCollection.InsertOne(context.Background(), msg)
	if err != nil {
		fmt.Println("Save Message To Mongo Error", err)
	}
}

func (h *HubManage) ForceLogOut(userId int) bool {
	if client, ok := h.Connections[userId]; ok {
		client.Close()
		return true
	}
	return false
}
