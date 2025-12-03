package jwtdeal

import "github.com/golang-jwt/jwt/v5"

//定义Claims的结构体

// 负载
type Claims struct {
	UserID               int `json:"user_id"`
	jwt.RegisteredClaims     //内置的字段
}
