package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/model"
	"context"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type sessiondao struct {
}

var SessionDao = new(sessiondao)

func (r *sessiondao) GetSessionListDao(userId int) ([]model.SessionMsg, error) {
	collection := dao.MessageDB.Collection("sessionmessage")
	filter := bson.M{
		"user_id": userId,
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
func (r *sessiondao) UpdateSessionDao(session model.SessionUpdate) bool {
	now := time.Now().Unix()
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
		},
	}
	_, err := collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		fmt.Println("Update Session Error:", err)
		return false
	}
	return true
}
