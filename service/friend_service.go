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

func (r *friendservice) SetFriendStatus(userinfo *model.UserInfo, friendInfo *model.UserInfo) bool {
	return repository.FriendDao.SetFriendStatusDao(userinfo, friendInfo)
}

func (r *friendservice) GetFriends(userId int) ([]model.UserInfo, error) {
	return repository.FriendDao.GetFriendsDao(userId)
}
