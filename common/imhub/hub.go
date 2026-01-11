package imhub

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/enum"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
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
	Ack         chan *AckMessage
	mu          sync.Mutex
	//注入业务能力
	GetGroupMemberIDs func(groupId int) ([]int, error)
}
type WarningMsg struct {
	Type string         `json:"type"`
	Data string         `json:"data"`
	Code enum.CloseCode `json:"code"`
}
type NotifyMsg struct {
	Type        string             `json:"type"`
	MsgStatus   enum.MessageStauts `json:"msg_status"`
	MsgId       int64              `json:"msg_id"`
	ClientMsgId int64              `json:"client_msg_id"`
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
			fmt.Printf("User: %d 上线了", client.UserId)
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
			//更新消息状态
			msg.Status = enum.MsgStatusSaved
			//1.Save Msg to MongoDB
			if !h.saveMessage(msg) {
				fmt.Println("Save Message Error")
				continue
			}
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
			ackmsg := AckMessage{
				Type:        "ack",
				MsgId:       msg.MsgId,
				MsgStatus:   enum.MsgStatusSaved,
				ClientMsgId: msg.ClientMsgId,
				From:        msg.From,
				To:          msg.To,
			}
			ackm, err := json.Marshal(ackmsg)
			if err != nil {
				fmt.Println("Marshal ackmsg Error")
				continue
			}
			//Push Msg
			h.mu.Lock()
			sender := h.Connections[msg.From]
			target := h.Connections[msg.To]
			h.mu.Unlock()
			if sender != nil {
				select {
				case sender.Send <- ackm:
				default:
					fmt.Println("Sender Channel Blocking drop")
				}
			}
			if target != nil {
				select {
				case target.Send <- m:
					msg.Status = enum.MsgStatusServerSent
				default:
					fmt.Println("Send Message Error Private")
					target.Close()
				}
			}
		case msg := <-h.Group:
			//TODO ACK
			ok := h.saveMessage(msg)
			if !ok {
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
		case ackmsg := <-h.Ack:
			if !updateMsgStatus(ackmsg) {
				fmt.Println("Update Msg Status Error")
				continue
			}
			//通知发送的客户端
			h.mu.Lock()
			sender := h.Connections[ackmsg.From]
			h.mu.Unlock()
			notifyMsg := NotifyMsg{
				Type:        "ack",
				MsgId:       ackmsg.MsgId,
				ClientMsgId: ackmsg.ClientMsgId,
				MsgStatus:   ackmsg.MsgStatus,
			}
			notifym, err := json.Marshal(notifyMsg)
			if err != nil {
				fmt.Println("Marshal Notify Msg Error")
				continue
			}
			if sender != nil {
				select {
				case sender.Send <- notifym:
				default:
					sender.Close()
				}
			} else {
				//TODO 离线消息确认
				fmt.Println("SenderClient Has Logged OUT")
			}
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
		//Construct ConversationId
		from, to := msg.From, msg.To
		if from > to {
			from, to = to, from
		}
		conversationId := "p:" + strconv.Itoa(from) + "_" + strconv.Itoa(to)
		conversationRedis, err := dao.RDB.Get(context.TODO(), "active:"+strconv.Itoa(msg.To)).Result()
		if err != nil {
			log.Println("Redis Get Key Error %v", err)
		}
		isChatting := false
		if conversationRedis == conversationId {
			isChatting = true
		}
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
				"is_active":          1,
			},
		}
		//==================================
		//Receiver
		receiverFilter := bson.M{
			"user_id":   msg.To,
			"target_id": msg.From,
			"conv_type": "private",
		}
		setData := bson.M{
			"update_at":          now,
			"last_msg_type":      msg.MsgType,
			"last_msg_content":   msg.Content,
			"last_msg_at":        now,
			"last_msg_user_name": msg.UserName,
			"is_active":          1,
		}
		receiverUpdate := bson.M{
			"$set": setData,
		}
		if isChatting {
			setData["last_read_at"] = now
			setData["unread_count"] = 0
		} else {
			receiverUpdate["$inc"] = bson.M{"unread_count": 1}
		}
		models := []mongo.WriteModel{
			mongo.NewUpdateOneModel().SetUpsert(true).SetFilter(senderFilter).SetUpdate(senderUpdate),
			mongo.NewUpdateOneModel().SetUpsert(true).SetFilter(receiverFilter).SetUpdate(receiverUpdate),
		}
		_, err = collection.BulkWrite(context.TODO(), models)
		if err != nil {
			fmt.Println("Wrong In BulkWrite")
			return false
		}
		return true
	} else if routetype == "group" {
		gmembers, err := dao.RDB.SMembers(context.TODO(), "group_active:"+strconv.Itoa(msg.GroupId)).Result()
		if err != nil {
			log.Println("Redis Get GroupMembers Error (updateSessionMsg)")
			return false
		}
		activeMap := make(map[int]struct{}, len(gmembers))
		for _, idStr := range gmembers {
			if id, err := strconv.Atoi(idStr); err == nil {
				activeMap[id] = struct{}{}
			}
		}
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
			_, isActive := activeMap[uid]
			var update bson.M
			if uid == msg.From || isActive {
				update = bson.M{
					"$set": bson.M{
						"last_read_at":       now,
						"update_at":          now,
						"unread_count":       0,
						"last_msg_type":      msg.MsgType,
						"last_msg_content":   msg.Content,
						"last_msg_at":        now,
						"last_msg_user_name": msg.UserName, // 谁发的、
						"is_active":          1,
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
						"is_active":          1,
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
func updateMsgStatus(ackMsg *AckMessage) bool {
	filter := bson.M{
		"msgid":  ackMsg.MsgId,
		"status": bson.M{"$lt": ackMsg.MsgStatus},
	}
	update := bson.M{
		"$set": bson.M{
			"status": ackMsg.MsgStatus,
		},
	}
	_, err := dao.MessageCollection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		fmt.Println("Update Message Error In Status")
		return false
	}
	return true
}
