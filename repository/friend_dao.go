package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/model"
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"gorm.io/gorm"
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

func (r *friendDao) SetFriendStatusDao(userInfo *model.UserInfo, friendInfo *model.UserInfo) bool {
	//添加事务 保证稳定
	tx := dao.DB.Begin()
	friendA := model.Friend{
		UserId:   userInfo.ID,
		FriendId: friendInfo.ID,
		Status:   1,
		CreateAt: time.Now(),
	}
	friendB := model.Friend{
		UserId:   friendInfo.ID,
		FriendId: userInfo.ID,
		Status:   1,
		CreateAt: time.Now(),
	}
	//添加一条好友信息到Mysql中
	if err := dao.DB.Create(&friendA).Error; err != nil {
		fmt.Println("DB Create Friend Error", err)
		tx.Rollback()
		return false
	}
	if err := dao.DB.Create(&friendB).Error; err != nil {
		fmt.Println("DB Create Friend Error", err)
		tx.Rollback()
		return false
	}
	tx.Commit()
	return true
}

func (r *friendDao) GetFriendsDao(userId int) ([]model.UserInfo, error) {
	var friendsIds []int
	var friendsInfo []model.UserInfo
	//查询好友信息 并且联表查询好友Id
	err := dao.DB.Table("friends").Where("user_id=?", userId).Pluck("friend_id", &friendsIds).Error
	if err != nil {
		return nil, err
	}
	//根据好友id  查询好友信息
	err2 := dao.DB.Table("userInfo").Where("id IN ?", friendsIds).Find(&friendsInfo).Error
	if err2 != nil {
		return nil, err2
	}
	return friendsInfo, nil
}

func (r *friendDao) RequestFriendDao(friendreq *model.FriendRequest) bool {
	//防止重复申请
	if friendreq.CreateAt.IsZero() {
		friendreq.CreateAt = time.Now()
	}
	err := dao.DB.Table("friend_request").Create(friendreq).Error
	if err != nil {
		fmt.Println("RequestFriend Error")
		return false
	}
	return true
}

func (r *friendDao) GetFriendReqDao(userId int) ([]model.FriendReqDetail, error) {
	var friendreqInfo []model.FriendReqDetail
	err := dao.DB.Table("friend_request AS f").Select("f.from_id,u.account,u.username,u.avatar_url,f.message").
		Joins("LEFT JOIN userInfo AS u ON f.from_id=u.id").
		Where("f.to_id=?", userId).Scan(&friendreqInfo).Error
	if err != nil {
		return nil, err
	}
	return friendreqInfo, nil
}

func (r *friendDao) RemoveFriendReqDao(userId int, friendId int) bool {
	err := dao.DB.Table("friend_request").Where("from_id=? AND to_id=? ", friendId, userId).Delete(&model.FriendRequest{}).Error
	if err != nil {
		return false
	}
	return true
}
func (r *friendDao) DeleteFriendDao(ctx context.Context, userId int, friendId int) (bool, error) {
	err := dao.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Table("friends").
			Where("(user_id IN (?,?) AND friend_id IN (?,?)) ", userId, friendId, userId, friendId).
			Delete(&model.Friend{})
		if res.Error != nil {
			return res.Error
		}
		//MySQL Delete Failed
		if res.RowsAffected == 0 {
			return errors.New("No Friendship to delete")
		}
		//给mongo设置成-1 表示无法发送消息 但是可见
		filter := bson.M{
			"$or": []bson.M{
				{"user_id": userId, "target_id": friendId},
				{"target_id": userId, "user_id": friendId},
			},
			"conv_type": "private",
		}
		update := bson.M{
			"$set": bson.M{"is_active": -1},
		}
		_, err := dao.MessageDB.Collection("sessionmessage").UpdateMany(ctx, filter, update)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return true, nil
}
