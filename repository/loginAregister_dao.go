package repository

import (
	"MyAPPFGO/common/util"
	"MyAPPFGO/dao"
	"MyAPPFGO/dto"
	"MyAPPFGO/model"
	"gorm.io/gorm"
)

// 查询数据库
type userInfoRespo struct {
}

var UserInfoRespo = new(userInfoRespo)

func (r *userInfoRespo) GetUserInfoByAccount(account string) (*model.UserInfo, error) {
	var userInfo model.UserInfo
	err := dao.DB.Where("account=?", account).First(&userInfo).Error
	if err != nil {
		return nil, err
	}
	return &userInfo, nil
}

func (r *userInfoRespo) RegisterUser(req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	var registerResp dto.RegisterResponse
	var userInfo model.UserInfo
	//生成唯一账号  todo 雪花算法
	for {
		account := util.GenerateAccount()
		var exist model.UserInfo
		err := dao.DB.Where("account=?", account).First(&exist).Error
		if err == gorm.ErrRecordNotFound {
			//没重复
			registerResp.Account = account
			userInfo.Account = account
			break
		}
	}

	registerResp.Username = req.Username
	//封装到userInfo 插入Mysql中
	userInfo.Username = req.Username
	userInfo.Password = req.Password
	//是否需要判断账号重复？
	//判断账号是否复杂度不够？

	//插入数据库
	if err := dao.DB.Create(&userInfo).Error; err != nil {
		return nil, err
	}
	return &registerResp, nil

}
