package service

import (
	"MyAPPFGO/config"
	"MyAPPFGO/model"
	"github.com/aliyun/aliyun-sts-go-sdk/sts"
)

func GenerateSTS() (*model.StsResponse, error) {
	//后端持有 阿里云控制台生成的 AccessKeyId、AccessKeySecret、RoleArn
	stsConf := config.Cfg.STS
	ossConf := config.Cfg.OSS
	//建立STS客户端
	client := sts.NewClient(stsConf.AccessKeyId, stsConf.AccessKeySecret, stsConf.RoleArn, "MyGoSTS")
	//后端调用阿里云 STS AssumeRole API，向阿里云要临时凭证
	//阿里云返回：临时 AccessKeyId、临时 AccessKeySecret、SecurityToken、过期时间
	resp, err := client.AssumeRole(stsConf.TokenExpireSecond)
	if err != nil {
		return nil, err
	}
	//后端把这些数据封装成 JSON 返回给安卓
	return &model.StsResponse{
		AccessKeyId:     resp.Credentials.AccessKeyId,
		AccessKeySecret: resp.Credentials.AccessKeySecret,
		SecurityToken:   resp.Credentials.SecurityToken,
		Expiration:      resp.Credentials.Expiration,
		Endpoint:        ossConf.Endpoint,
		BucketName:      ossConf.BucketName,
	}, nil
}
