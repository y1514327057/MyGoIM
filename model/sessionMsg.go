package model

// MongoDB
// 写时冗余
type SessionMsg struct {
	UserId   int    `bson:"user_id" json:"user_id"`
	ConvType string `bson:"conv_type" json:"conv_type"`
	TargetId int    `bson:"target_id" json:"target_id"`
	//Need to Update
	LastReadAt  int64 `bson:"last_read_at" json:"last_read_at"`
	UnreadCount int   `bson:"unread_count" json:"unread_count"`
	UpdateAt    int64 `bson:"update_at" json:"update_at"`
	//Group Last Msg
	LastMsgType     string `json:"last_msg_type" bson:"last_msg_type"`
	LastMsgContent  string `json:"last_msg_content" bson:"last_msg_content"`
	LastMsgUserName string `json:"last_msg_user_name" bson:"last_msg_user_name"`
	LastMsgAt       int64  `json:"last_msg_at" bson:"last_msg_at"`
	IsActive        int    `json:"is_active" bson:"is_active"`
	//Private ReceiverInfo  Session
	AvatarUrl string `json:"avatar_url"`
	UserName  string `json:"user_name"`
	//冗余信息
	CurrentRole int `json:"current_role" gorm:"default:-1"`
}

// Update
type SessionUpdate struct {
	UserId   int    `bson:"user_id" json:"user_id"`
	ConvType string `bson:"conv_type" json:"conv_type"`
	TargetId int    `bson:"target_id" json:"target_id"`
}
