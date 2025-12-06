package model

// 数据库中的字段
type UserInfo struct {
	ID        int    `json:"id" gorm:"primaryKey;autoIncrement"` //数据库中的id
	Account   string `json:"account" gorm:"unique;not null"`     //账号
	Username  string `json:"username" gorm:"not null"`           //用户昵称
	Password  string `json:"password" gorm:"not null"`           //密码
	AvatarURL string `json:"avatar_url"`                         //头像地址
	Signature string `json:"signature"`                          //签名
	Gender    int    `json:"gender"`                             //性别
	Region    string `json:"region"`                             //地区
	Grade     int    `json:"grade"`                              //等级
}

func (UserInfo) TableName() string {
	return "userInfo"
}

// UserUpdate Info
type UserProfile struct {
	Username  string `json:"username"`
	Signature string `json:"signature"`
	Gender    int    `json:"gender"`
	Region    string `json:"region"`
}
