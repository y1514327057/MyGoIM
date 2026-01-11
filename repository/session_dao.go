package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/enum"
	"MyAPPFGO/model"
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type sessiondao struct {
}

var SessionDao = new(sessiondao)

func (r *sessiondao) GetSessionListDao(userId int) ([]model.SessionMsg, error) {
	collection := dao.MessageDB.Collection("sessionmessage")
	filter := bson.M{
		"user_id":   userId,
		"is_active": bson.M{"$in": []int{-1, 1}},
	}
	opts := options.Find().SetSort(bson.D{
		{Key: "update_at", Value: -1},
	}).SetLimit(20)
	cursor, err := collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	var messages []model.SessionMsg
	if err := cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}
	return messages, nil
}

// 不需要事务，即时更新失败也不会有啥错误,下次继续
func (r *sessiondao) UpdateSessionDao(session model.SessionUpdate) bool {
	now := time.Now().Unix()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	collection := dao.MessageDB.Collection("sessionmessage")
	filter := bson.M{
		"user_id":   session.UserId,
		"conv_type": session.ConvType,
		"target_id": session.TargetId,
	}
	update := bson.M{
		"$set": bson.M{
			"last_read_at": now,
			"unread_count": 0,
			"is_active":    1,
		},
	}
	if _, err := collection.UpdateOne(ctx, filter, update); err != nil {
		fmt.Println("Update Session Error:", err)
		return false
	}
	//Update Message
	filter2 := bson.M{
		"routetype": session.ConvType,
		"from":      session.TargetId,
		"to":        session.UserId,
		"status":    bson.M{"$lt": enum.MsgStatusRead},
	}
	update2 := bson.M{
		"$set": bson.M{
			"status":    enum.MsgStatusRead,
			"is_active": 1,
		},
	}
	_, err := dao.MessageCollection.UpdateMany(ctx, filter2, update2)
	if err != nil {
		log.Println("Update Message Error(UpdateSessionDao)")
		return false
	}
	return true
}
