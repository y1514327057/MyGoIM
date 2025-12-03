package service

import (
	"MyAPPFGO/dto"
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
)

// 登录和注册service
type loginAndregisterservice struct {
}

var LoginAndRegisterService = new(loginAndregisterservice)

func (s *loginAndregisterservice) GetUserInfoByAccount(account string) (*model.UserInfo, error) {
	return repository.UserInfoRespo.GetUserInfoByAccount(account)
}

func (s *loginAndregisterservice) RegisterUser(req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	return repository.UserInfoRespo.RegisterUser(req)
}
