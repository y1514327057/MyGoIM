package model

import "time"

type Friend struct {
	ID                 int       `json:"id"`
	UserId             int       `json:"usr_id"`
	FriendId           int       `json:"friend_id"`
	Status             int       `json:"status"`
	FriendNickName     string    `json:"friend_nickname"`
	FriendAvatar       string    `json:"friend_avatar"`
	FriendSignature    string    `json:"friend_signature"`
	FriendOnlineStatus int       `json:"friend_online_status"`
	CreateAt           time.Time `json:"create_at"`
}
