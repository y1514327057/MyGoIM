package repository

import "MyAPPFGO/dao"

type groupdao struct {
}

var GroupDao = new(groupdao)

func (r *groupdao) GetGroupIdsDao(groupId int) ([]int, error) {
	var members []int
	err := dao.DB.Table("groupmembers").Where("group_id=?", groupId).Pluck("user_id", &members).Error
	if err != nil {
		return nil, err
	}
	return members, nil
}
