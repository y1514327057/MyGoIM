package model

import "time"

// 返回给客户端的数据结构
type StsResponse struct {
	AccessKeyId     string    `json:"access_key_id"`
	AccessKeySecret string    `json:"access_key_secret"`
	SecurityToken   string    `json:"security_token"`
	Expiration      time.Time `json:"expiration"`
	Endpoint        string    `json:"endpoint"`
	BucketName      string    `json:"bucket_name"`
}
