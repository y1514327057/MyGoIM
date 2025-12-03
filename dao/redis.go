package dao

import (
	"MyAPPFGO/config"
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
)

// Redis数据库
var RDB *redis.Client

// 初始化
func InitRedis() {
	c := config.Cfg.Redis
	RDB = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", c.Host, c.Port),
		Password: c.Password,
		DB:       c.DB,
	})
	//测试连接
	_, err := RDB.Ping(context.Background()).Result()
	if err != nil {
		panic("fail to connect to redis: " + err.Error())
	}
	fmt.Println("Redis connect successfully")
}
