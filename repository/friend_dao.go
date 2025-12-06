package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/model"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type friendDao struct {
}

var FriendDao = new(friendDao)

func (r *friendDao) GetStatusDao(userId int, friendId int) (*model.Friend, error) {
	//默认是 Friend->friends
	var friend model.Friend
	//从好友表中查询数据库是否是一样的
	err := dao.DB.Where("user_id=? AND friend_id=? AND status=?", userId, friendId, 1).First(&friend).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		} else {
			fmt.Println("DB Friend Error")
			return nil, err
		}
	}
	return &friend, nil
}

func (r *friendDao) SetFriendStatusDao(userId int, friendInfo *model.UserInfo) bool {
	friend := model.Friend{
		UserId:             userId,
		FriendId:           friendInfo.ID,
		Status:             1,
		FriendNickName:     friendInfo.Username,
		FriendAvatar:       friendInfo.AvatarURL,
		FriendSignature:    friendInfo.Signature,
		FriendOnlineStatus: 1,
		CreateAt:           time.Now(),
	}
	//添加一条好友信息到Mysql中
	if err := dao.DB.Create(&friend).Error; err != nil {
		fmt.Println("DB Create Friend Error", err)
		return false
	}
	return true
}
