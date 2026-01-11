package dao

import (
	"MyAPPFGO/config"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var MDB *mongo.Client
var MessageDB *mongo.Database
var MessageCollection *mongo.Collection

func InitMongo() {
	c := config.Cfg.Mongo

	uri := fmt.Sprintf("mongodb://%s:%s@%s:%d/admin", c.User, c.Password, c.Host, c.Port)

	clientOptions := options.Client().ApplyURI(uri)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 连接 Mongo
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		fmt.Println("Mongo Connect Error", err)
		return
	}

	// Ping 测试
	if err = client.Ping(ctx, nil); err != nil {
		fmt.Println("Mongo Ping Error", err)
		return
	}

	// 保存全局 client
	MDB = client
	MessageDB = MDB.Database("im_chat")
	MessageCollection = MessageDB.Collection("message")

	fmt.Println("Mongo Connect Successfully")
}

type MessageReadUpdate struct {
	MsgId       int64
	ClientMsgId int64
	From        int
	To          int
}
