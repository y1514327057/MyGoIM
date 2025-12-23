package service

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/repository"
)

type privateservice struct {
}

var PrivateService = new(privateservice)

func (r *privateservice) GetPrivateHistory(userId int, friendId int, beforetime int64) ([]imhub.Message, error) {
	return repository.PrivateDao.GetPrivateHistoryDao(userId, friendId, beforetime)
}
