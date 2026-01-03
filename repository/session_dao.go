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
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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

// MongoDB的事务
func (r *sessiondao) UpdateSessionDao(session model.SessionUpdate) bool {
	//Start Transaction Session
	transaction, err := dao.MessageDB.Client().StartSession()
	if err != nil {
		log.Println("Start Session Error", err)
		return false
	}
	defer transaction.EndSession(context.TODO())
	//Open Transaction
	err = transaction.StartTransaction()
	if err != nil {
		return false
	}
	err = mongo.WithSession(context.TODO(), transaction, func(sessCtx mongo.SessionContext) error {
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
		if _, err = collection.UpdateOne(sessCtx, filter, update); err != nil {
			fmt.Println("Update Session Error:", err)
			return err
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
				"status": enum.MsgStatusRead,
			},
		}
		_, err = dao.MessageCollection.UpdateMany(sessCtx, filter2, update2)
		if err != nil {
			log.Println("Update Message Error(UpdateSessionDao)")
			return err
		}
		//Commit Transaction
		return transaction.CommitTransaction(sessCtx)
	})
	//如果err不是null的话 触发回滚
	if err != nil {
		log.Printf("Transaction error, rolling back : %v", err)
		transaction.AbortTransaction(context.TODO())
		return false
	}
	return true
}
