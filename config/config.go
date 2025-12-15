package config

import (
	"gopkg.in/yaml.v3"
	"os"
)

type MySQLConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DB       string `yaml:"db"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}
type MongoConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DB       string `yaml:"db"`
}

type JwtConfig struct {
	Secret  string `yaml:"secret"`
	Expires string `yaml:"expires"`
}

type STSConfig struct {
	AccessKeyId       string `yaml:"accessKeyId"`
	AccessKeySecret   string `yaml:"accessKeySecret"`
	Endpoint          string `yaml:"endpoint"`
	RoleArn           string `yaml:"roleArn"`
	TokenExpireSecond uint   `yaml:"tokenExpireSecond"`
}
type OssConfig struct {
	Endpoint   string `yaml:"endpoint"`
	BucketName string `yaml:"bucketName"`
}

type Config struct {
	MySQL MySQLConfig `yaml:"mysql"`
	Redis RedisConfig `yaml:"redis"`
	Mongo MongoConfig `yaml:"mongo"`
	JWT   JwtConfig   `yaml:"jwt"`
	STS   STSConfig   `yaml:"sts"`
	OSS   OssConfig   `yaml:"oss"`
}

// 全局变量
var Cfg Config

// 加载yaml配置
func InitConfig() {
	data, err := os.ReadFile("config/config.yaml")
	if err != nil {
		panic("failed to read config file: " + err.Error())
	}
	//将data数据 解析到 Cfg中
	err = yaml.Unmarshal(data, &Cfg)
	if err != nil {
		panic("failed to unmarshal config: " + err.Error())
	}
}
