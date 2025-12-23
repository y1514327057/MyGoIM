package repository

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/dao"
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type privatedao struct {
}

var PrivateDao = new(privatedao)

func (r *privatedao) GetPrivateHistoryDao(userId int, friendId int, beforetime int64) ([]imhub.Message, error) {
	var messages []imhub.Message
	filter := bson.M{
		"routetype": "private",
		"$or": []bson.M{
			{
				"from": userId,
				"to":   friendId,
			},
			{"from": friendId,
				"to": userId,
			},
		},
	}
	if beforetime > 0 {
		filter["createat"] = bson.M{"$lt": beforetime}
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "createat", Value: -1}}).
		SetLimit(20)
	cursor, err := dao.MessageCollection.Find(context.TODO(), filter, opts)
	defer cursor.Close(context.TODO())
	if err != nil {
		return nil, err
	}
	if err := cursor.All(context.TODO(), &messages); err != nil {
		return nil, err
	}
	return messages, nil
}
