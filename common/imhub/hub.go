package imhub

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/enum"
	"context"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"sync"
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
	mu          sync.Mutex
	//注入业务能力
	GetGroupMemberIDs func(groupId int) ([]int, error)
}
type WarningMsg struct {
	Type string         `json:"type"`
	Data string         `json:"data"`
	Code enum.CloseCode `json:"code"`
}

func (h *HubManage) Run() {
	for {
		select {
		case client := <-h.Register:
			data, _ := json.Marshal(WarningMsg{
				Type: "system",
				Data: "You have been logged out due to another login",
				Code: enum.CloseKickedByAnotherLogin,
			})
			var oldClient *Client
			h.mu.Lock()
			if oc, ok := h.Connections[client.UserId]; ok {
				oldClient = oc
				delete(h.Connections, oldClient.UserId)
			}
			//Register For new Client
			h.Connections[client.UserId] = client
			h.mu.Unlock()
			//锁外处理旧客户端的清理
			if oldClient != nil {
				go func(oc *Client, msg []byte) {
					select {
					case oc.Send <- msg:
						select {
						case <-time.After(time.Millisecond * 200):
						case <-oc.Send:
						}
					case <-time.After(time.Second * 1):
					}
					oc.Close()
				}(oldClient, data)
			}
		case client := <-h.Unregister:
			h.mu.Lock()
			if currentClient, ok := h.Connections[client.UserId]; ok && currentClient == client {
				delete(h.Connections, client.UserId)
			}
			h.mu.Unlock()
			safeClose(client.Send)
			client.Conn.Close()
			fmt.Printf("User %v Left", client.UserId)
		case msg := <-h.BroadCast:
			if !h.saveMessage(msg) {
				fmt.Println("Save Message Error")
				continue
			}
			m, ok := h.marshalAndHandleError(msg, "BroadCast")
			if !ok {
				fmt.Println("Json Marshal Error(BroadCast)")
				continue
			}
			h.mu.Lock()
			conns := make([]*Client, 0, len(h.Connections))
			for _, c := range h.Connections {
				conns = append(conns, c)
			}
			h.mu.Unlock()
			for _, c := range conns {
				select {
				case c.Send <- m:
				default:
					c.Close()
				}
			}
		case msg := <-h.PrivateMsg:
			//1.Save Msg to MongoDB
			if !h.saveMessage(msg) {
				fmt.Println("Save Message Error")
				continue
			}
			//更新消息状态
			msg.Status = enum.MsgStatusSaved
			//2.Marshal Msg to []byte
			m, ok := h.marshalAndHandleError(msg, "PrivateMsg")
			if !ok {
				fmt.Println("Json marshal Error(Private)")
				continue
			}
			//3.Update SessionMsg in MongoDB
			if !h.updateSessionMsg(msg) {
				fmt.Println("Update Session Msg Error")
				continue
			}

			//Push Msg
			h.mu.Lock()
			target := h.Connections[msg.To]
			h.mu.Unlock()
			if target != nil {
				select {
				case target.Send <- m:
				default:
					target.Close()
				}
			}
		case msg := <-h.Group:
			ok := h.saveMessage(msg)
			if !ok {
			https: //goproxy.cn,direct
				fmt.Println("Save Message Error")
				continue
			}
			m, ok := h.marshalAndHandleError(msg, "Group")
			if !ok {
				fmt.Println("Json marshal Error(Group)")
				continue
			}
			//Update Session
			if !h.updateSessionMsg(msg) {
				fmt.Println("Update Session Group ERROR")
				continue
			}
			//遍历加入Group中的UserID
			groupIds, err := h.GetGroupMemberIDs(msg.GroupId)
			if err != nil {
				fmt.Println("Get GroupIds Error")
				continue
			}
			h.mu.Lock()
			targets := make([]*Client, 0, len(groupIds))

			for _, uid := range groupIds {
				if c, ok := h.Connections[uid]; ok {
					targets = append(targets, c)
				}
			}
			h.mu.Unlock()
			for _, c := range targets {
				select {
				case c.Send <- m:
				default:
					c.Close()
				}
			}
		case <-h.System:
			//TODO系统消息
			continue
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
func (h *HubManage) saveMessage(msg *Message) bool {
	msg.CreateAt = time.Now().Unix()
	_, err := dao.MessageCollection.InsertOne(context.Background(), msg)
	if err != nil {
		fmt.Println("Save Message To Mongo Error", err)
		return false
	}
	return true
}

// TODO读写扩散 优化方向
func (h *HubManage) updateSessionMsg(msg *Message) bool {
	collection := dao.MessageDB.Collection("sessionmessage")
	now := time.Now().Unix()
	routetype := msg.RouteType
	if routetype == "private" {
		//Sender
		senderFilter := bson.M{
			"user_id":   msg.From,
			"target_id": msg.To,
			"conv_type": "private",
		}
		senderUpdate := bson.M{
			"$set": bson.M{
				"last_read_at":       now,
				"update_at":          now,
				"unread_count":       0,
				"last_msg_type":      msg.MsgType,
				"last_msg_content":   msg.Content,
				"last_msg_at":        now,
				"last_msg_user_name": msg.UserName,
			},
		}
		//==================================
		//Receiver
		receiverFilter := bson.M{
			"user_id":   msg.To,
			"target_id": msg.From,
			"conv_type": "private",
		}
		receiverUpdate := bson.M{
			"$set": bson.M{
				"update_at":          now,
				"last_msg_type":      msg.MsgType,
				"last_msg_content":   msg.Content,
				"last_msg_at":        now,
				"last_msg_user_name": msg.UserName,
			},
			"$inc": bson.M{
				"unread_count": 1,
			},
		}
		models := []mongo.WriteModel{
			mongo.NewUpdateOneModel().SetUpsert(true).SetFilter(senderFilter).SetUpdate(senderUpdate),
			mongo.NewUpdateOneModel().SetUpsert(true).SetFilter(receiverFilter).SetUpdate(receiverUpdate),
		}
		_, err := collection.BulkWrite(context.TODO(), models)
		if err != nil {
			fmt.Println("Wrong In BulkWrite")
			return false
		}
	} else if routetype == "group" {
		groupids, err := h.GetGroupMemberIDs(msg.GroupId)
		if err != nil {
			return false
		}
		var models []mongo.WriteModel
		for _, uid := range groupids {
			filter := bson.M{
				"user_id":   uid,
				"target_id": msg.GroupId,
				"conv_type": "group",
			}
			var update bson.M
			if uid == msg.From {
				update = bson.M{
					"$set": bson.M{
						"last_read_at":       now,
						"update_at":          now,
						"unread_count":       0,
						"last_msg_type":      msg.MsgType,
						"last_msg_content":   msg.Content,
						"last_msg_at":        now,
						"last_msg_user_name": msg.UserName, // 谁发的
					},
				}
			} else {
				update = bson.M{
					"$set": bson.M{
						"update_at":          now,
						"last_msg_type":      msg.MsgType,
						"last_msg_content":   msg.Content,
						"last_msg_at":        now,
						"last_msg_user_name": msg.UserName,
					},
					"$inc": bson.M{
						"unread_count": 1,
					},
				}
			}
			model := mongo.NewUpdateOneModel().SetUpsert(true).SetFilter(filter).SetUpdate(update)
			models = append(models, model)
		}
		if len(models) > 0 {
			_, err := collection.BulkWrite(context.TODO(), models)
			if err != nil {
				fmt.Println("Wrong In BulkWrite")
				return false
			}
		}
	}
	return true
}

func (h *HubManage) ForceLogOut(userId int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if client, ok := h.Connections[userId]; ok {
		client.Close()
		return true
	}
	return false
}
func safeClose(ch chan []byte) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}
