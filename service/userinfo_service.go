package service

import (
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
)

type userinfoservice struct {
}

var UserInfoService = new(userinfoservice)

func (r *userinfoservice) UpdateImageService(userId int, image string) bool {
	return repository.UserInfoDao.UpdateImageDao(userId, image)
}

func (r *userinfoservice) UpdateProfileService(userId int, profile *model.UserProfile) bool {
	return repository.UserInfoDao.UpdateProfileDao(userId, profile)
}

// 获取当前账号信息 根据ID
func (r *userinfoservice) GetUserInfoIdService(userId int) (*model.UserInfo, error) {
	return repository.UserInfoDao.GetUserInfoById(userId)
}

func (r *userinfoservice) GetUsersByIds(uids []int) ([]model.UserInfo, error) {
	return repository.UserInfoDao.GetUsersByIdsDao(uids)
}
