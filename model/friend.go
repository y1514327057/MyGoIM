package model

import "time"

type Friend struct {
	ID       int       `json:"id"`
	UserId   int       `json:"usr_id"`
	FriendId int       `json:"friend_id"`
	Status   int       `json:"status"`
	CreateAt time.Time `json:"create_at"`
}

type FriendRequest struct {
	ID       int       `json:"id"`
	FromID   int       `json:"from_id"`
	ToID     int       `json:"to_id"`
	Message  string    `json:"message"`
	CreateAt time.Time `json:"create_at"`
}

type FriendRequestHandle struct {
	RequestId int `json:"request_id"`
	Action    int `json:"action"` //0拒绝,1同意
}

type FriendReqDetail struct {
	FromID    int    `json:"id"`
	Account   string `json:"account"`
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
	Message   string `json:"message"`
}
