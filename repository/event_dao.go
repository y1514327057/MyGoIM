package repository

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/dao"
	"MyAPPFGO/enum"
	"MyAPPFGO/model"
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type eventdao struct {
}

var EventDao = new(eventdao)

func (e *eventdao) SelectMsgStatusDao(session model.SessionUpdate) ([]imhub.Message, error) {
	log.Println("SelectMsgStatusDao Start......")
	var messages []imhub.Message
	filter := bson.M{
		"from":      session.TargetId,
		"routetype": session.ConvType,
		"to":        session.UserId,
		"status":    bson.M{"$lt": enum.MsgStatusRead},
	}
	opts := options.Find().SetSort(bson.D{{Key: "createat", Value: -1}}).SetLimit(99)
	cursor, err := dao.MessageCollection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())
	if err = cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}
	return messages, nil
}
