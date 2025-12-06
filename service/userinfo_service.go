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
