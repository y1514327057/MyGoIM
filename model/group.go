package model

import "time"

type Group struct {
	ID          int       `json:"id"`
	GroupId     int       `json:"group_id"`
	GroupName   string    `json:"group_name"`
	GroupAvatar string    `json:"group_avatar"`
	CreateAt    time.Time `json:"create_at"`
}

type GroupMembers struct {
	ID      int       `json:"id"`
	GroupId int       `json:"group_id"`
	UserId  int       `json:"user_id"`
	Role    int       `json:"role"`
	JointAt time.Time `json:"joint_at"`
	//冗余信息
	UserName  string `json:"user_name"`
	AvatarUrl string `json:"avatar_url"`
}
