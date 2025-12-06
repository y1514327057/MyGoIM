package model

import "time"

type Friend struct {
	ID       int       `json:"id"`
	UserId   int       `json:"usr_id"`
	FriendId int       `json:"friend_id"`
	Status   int       `json:"status"`
	CreateAt time.Time `json:"create_at"`
}
