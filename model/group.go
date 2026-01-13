package model

import "time"

type Group struct {
	GroupId     int       `json:"group_id"`
	GroupName   string    `json:"group_name"`
	GroupAvatar string    `json:"group_avatar"`
	CreateAt    time.Time `json:"create_at"`
	//冗余信息
	CurrentRole int `json:"current_role" gorm:"-"`
}

type GroupMembers struct {
	GroupId  int       `json:"group_id"`
	UserId   int       `json:"user_id"`
	Role     int       `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
	//冗余信息
	UserName  string `json:"user_name" gorm:"-"`
	AvatarUrl string `json:"avatar_url" gorm:"-"`
}
type GenerateGroup struct {
	GroupName   string    `json:"group_name"`
	GroupId     int       `json:"group_id" gorm:"primaryKey"`
	GroupAvatar string    `json:"group_avatar"`
	CreateAt    time.Time `json:"create_at" gorm:"autoCreateTime"`
}
type GroupRequest struct {
	GroupId           int        `json:"group_id"`
	UserId            int        `json:"user_id"`
	ApplicationReason string     `json:"application_reason"`
	ApplicationTime   time.Time  `json:"application_time" gorm:"autoCreateTime"`
	HandleRole        int        `json:"handle_role" gorm:"default:-1"`
	HandleBy          int        `json:"handle_by" gorm:"default:-1"`
	HandleTime        *time.Time `json:"handle_time"`
	Status            int        `json:"status"` //0申请,1允许,2拒绝
	//查询请求时当前的 请求角色
	CurrentRole int `json:"current_role" gorm:"-"`
	//冗余信息
	HandleName  string `json:"handle_name" gorm:"-"`
	UserName    string `json:"user_name" gorm:"-"`
	UserAvatar  string `json:"user_avatar" gorm:"-"`
	GroupName   string `json:"group_name" gorm:"-"`
	GroupAvatar string `json:"group_avatar" gorm:"-"`
}
type UpdateGroup struct {
	GroupId     int    `json:"group_id"`
	GroupName   string `json:"group_name"`
	GroupAvatar string `json:"group_avatar"`
}
