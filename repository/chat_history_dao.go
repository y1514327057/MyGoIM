package repository

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/dao"
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// 从MongoDB中查询数据 然后返回
type chathistorydao struct {
}

var ChatHistoryDao = new(chathistorydao)

func (r *chathistorydao) GetChatHistoryDao(userId int, friendId int) ([]imhub.Message, error) {
	//查询条件  bson.M就是map[string]interface{}的别名
	filter := bson.M{
		"$or": []bson.M{
			{"from": userId, "to": friendId},
			{"from": friendId, "to": userId},
		},
	}
	//排序规则
	opts := options.Find().SetSort(bson.D{{"createat", 1}})
	chats, err := dao.MessageCollection.Find(context.Background(), filter, opts) //chats是一个游标 可以慢慢读取
	if err != nil {
		return nil, err
	}
	defer chats.Close(context.Background())
	var messages []imhub.Message
	for chats.Next(context.Background()) {
		var msg imhub.Message
		if err := chats.Decode(&msg); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, nil
}
func (r *chathistorydao) GetGroupChatHistoryDao(groupId int, beforetime int64) ([]imhub.Message, error) {
	filter := bson.M{
		"groupid": groupId,
	}
	if beforetime > 0 {
		filter["createat"] = bson.M{"$lt": beforetime}
	}
	opts := options.Find().SetSort(bson.D{{Key: "createat", Value: -1}}).SetLimit(20)
	cursor, err := dao.MessageCollection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	var messages []imhub.Message
	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}
	return messages, nil
}
