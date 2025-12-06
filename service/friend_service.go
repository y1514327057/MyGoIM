package service

import (
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
)

type friendservice struct{}

var FriendService = new(friendservice)

func (r *friendservice) GetFriendStatus(userId int, friendId int) (*model.Friend, error) {
	return repository.FriendDao.GetStatusDao(userId, friendId)
}

func (r *friendservice) SetFriendStatus(userId int, friendInfo *model.UserInfo) bool {
	return repository.FriendDao.SetFriendStatusDao(userId, friendInfo)
}
