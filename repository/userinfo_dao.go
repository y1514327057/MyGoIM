package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/model"
	"fmt"
)

type userinfodao struct {
}

var UserInfoDao = new(userinfodao)

func (r *userinfodao) UpdateImageDao(userId int, image string) bool {
	err := dao.DB.Table("userInfo").Where("id=?", userId).Update("avatar_url", image).Error
	if err != nil {
		return false
	}
	return true
}

func (r *userinfodao) UpdateProfileDao(userId int, profile *model.UserProfile) bool {
	if err := dao.DB.Table("userInfo").Model(&model.UserProfile{}).Where("id=?", userId).Updates(profile).Error; err != nil {
		fmt.Println("Update Profile error")
		return false
	}
	return true
}

func (r *userinfodao) GetUserInfoById(userId int) (*model.UserInfo, error) {
	var userInfo model.UserInfo
	err := dao.DB.Table("userInfo").Where("id=?", userId).First(&userInfo).Error
	if err != nil {
		fmt.Println("Select UserInfo Error")
		return nil, err
	}
	return &userInfo, nil
}

// 数据量小用副本 大了用指针
func (r *userinfodao) GetUsersByIdsDao(uids []int) ([]model.UserInfo, error) {
	var userInfos []model.UserInfo
	err := dao.DB.Table("userInfo").Where("id IN ?", uids).Find(&userInfos).Error
	if err != nil {
		return nil, err
	}
	return userInfos, nil
}
