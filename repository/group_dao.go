package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/model"
	"fmt"
)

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

func (r *groupdao) GetGroupDao(userId int) ([]model.Group, error) {
	var groups []model.Group
	err := dao.DB.Table("`groups`").
		Select("`groups`.*").
		Joins("inner join groupmembers on groupmembers.group_id=groups.group_id").
		Where("groupmembers.user_id=?", userId).Find(&groups).Error
	if err != nil {
		fmt.Println("MySQL:", err)
		return nil, err
	}
	return groups, nil
}
func (r *groupdao) GetRolesByIdsDao(uids []int, groupId int) ([]model.GroupMembers, error) {
	var roles []model.GroupMembers
	err := dao.DB.Table("groupmembers").Where("user_id IN ? AND group_id=?", uids, groupId).Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}
func (r *groupdao) GetGroupMateDao(groupId int) ([]*model.GroupMembers, error) {
	var groupmates []*model.GroupMembers
	err := dao.DB.Table("groupmembers").Where("group_id=?", groupId).Find(&groupmates).Error
	if err != nil {
		return nil, err
	}
	return groupmates, nil
}
func (r *groupdao) GetGroupInfosDao(uids []int) ([]model.Group, error) {
	var groups []model.Group
	err := dao.DB.Table("groups").Where("group_id IN ?", uids).Find(&groups).Error
	if err != nil {
		return nil, err
	}
	return groups, nil
}
