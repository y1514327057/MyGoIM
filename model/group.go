package model

import "time"

type Group struct {
	GroupId     int       `json:"group_id"`
	GroupName   string    `json:"group_name"`
	GroupAvatar string    `json:"group_avatar"`
	CreateAt    time.Time `json:"create_at"`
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
}
