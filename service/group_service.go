package service

import "MyAPPFGO/repository"

type groupservice struct {
}

var GroupService = new(groupservice)

func (r *groupservice) GetGroupIds(groupId int) ([]int, error) {
	return repository.GroupDao.GetGroupIdsDao(groupId)
}
