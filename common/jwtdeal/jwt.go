package jwtdeal

import (
	"MyAPPFGO/config"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

// JWT登录鉴权
var jwtKey = []byte(config.Cfg.JWT.Secret)

// 生成用户Token
func GenerateToken(userID int) (string, error) {
	//获取自己配置的JWT过期时间
	duration, err := time.ParseDuration(config.Cfg.JWT.Expires)
	if err != nil {
		return "no", err
	}
	//负载load
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)), //过期时间 当前时间+过期时间
			Issuer:    "MyGO",                                       //发行者
			IssuedAt:  jwt.NewNumericDate(time.Now()),               //签发时间
		},
	}
	//签名算法  防止篡改
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	//加密算法  隐藏内容
	signedToken, err := token.SignedString(jwtKey)
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

// 解析Token
func ParseToken(signedToken string) (*Claims, error) {
	claims := &Claims{}
	/**
	解析 token 字符串（按 . 分成三段 header.payload.signature）
	校验签名（确认没有被篡改）
	解码 payload 并填充到你传入的 Claims 结构体
	校验标准字段（exp、iat、nbf）
	返回 token 对象，可从 Claims 中读取业务数据
	*/
	token, err := jwt.ParseWithClaims(signedToken, claims, func(token *jwt.Token) (any, error) {
		// 检查签名算法是否是 HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return jwtKey, nil
	})

	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token is InValid")
	}
	return claims, nil
}
