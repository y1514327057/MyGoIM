package service

import (
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
	"context"
	"errors"
	"log"
)

type friendservice struct{}

var FriendService = new(friendservice)

// 查询好友状态
func (r *friendservice) GetFriendStatus(userId int, friendId int) (*model.Friend, error) {
	return repository.FriendDao.GetStatusDao(userId, friendId)
}

func (r *friendservice) SetFriendStatus(userinfo *model.UserInfo, friendInfo *model.UserInfo) bool {
	return repository.FriendDao.SetFriendStatusDao(userinfo, friendInfo)
}

func (r *friendservice) GetFriends(userId int) ([]model.UserInfo, error) {
	return repository.FriendDao.GetFriendsDao(userId)
}

func (r *friendservice) RequestFriend(friendreq *model.FriendRequest) bool {
	return repository.FriendDao.RequestFriendDao(friendreq)
}
func (r *friendservice) GetFriendReq(userId int) ([]model.FriendReqDetail, error) {
	return repository.FriendDao.GetFriendReqDao(userId)
}
func (r *friendservice) RemoveFriendReq(userId int, friendId int) bool {
	return repository.FriendDao.RemoveFriendReqDao(userId, friendId)
}
func (r *friendservice) DeleteFriend(ctx context.Context, userId int, friendId int) bool {
	ok, err := repository.FriendDao.DeleteFriendDao(ctx, userId, friendId)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			log.Println("操作失败,删除超时")
		}
		return false
	}
	if !ok {
		return false
	}
	return true
}
