package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/model"
	"fmt"
	"time"

	"gorm.io/gorm"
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
func (r *groupdao) GenerateGroupDao(userId int, groupInfo model.GenerateGroup) (model.Group, error) {
	var groupInformation model.Group
	//开启事务
	err := dao.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("`groups`").Create(&groupInfo).Error; err != nil {
			return err
		}
		newMember := model.GroupMembers{GroupId: groupInfo.GroupId, UserId: userId, Role: 0, JoinedAt: time.Now()}
		if err := tx.Table("groupmembers").
			Create(&newMember).Error; err != nil {
			return err
		}
		groupInformation.GroupId = groupInfo.GroupId
		groupInformation.GroupAvatar = groupInfo.GroupAvatar
		groupInformation.GroupName = groupInfo.GroupName
		groupInformation.CreateAt = groupInfo.CreateAt
		return nil
	})
	return groupInformation, err
}
func (r *groupdao) GetCurrentRoleDao(userId int, groupId int) (int, error) {
	var role int
	err := dao.DB.Table("groupmembers").Where("user_id=? AND group_id=?", userId, groupId).Pluck("role", &role).Error
	if err != nil {
		return -1, err
	}
	return role, nil
}
func (r *groupdao) GenerateGroupRequestDao(groupRequest model.GroupRequest) error {
	//防止重复申请
	err := dao.DB.Table("group_request").Create(&groupRequest).Error
	if err != nil {
		return err
	}
	return nil
}
func (r *groupdao) GetGroupRequestExist(groupReuqest model.GroupRequest) (bool, error) {
	var countnum int64
	err := dao.DB.Table("group_request").Where("group_id=? AND user_id=?", groupReuqest.GroupId, groupReuqest.UserId).Count(&countnum).Error
	if err != nil {
		return false, err
	}
	if countnum > 0 {
		return true, nil
	}
	return false, nil
}
func (r *groupdao) GetGroupInforByIdDao(groupId int) (model.Group, error) {
	var groupInfo model.Group
	if err := dao.DB.Table("`groups`").Where("group_id=?", groupId).Find(&groupInfo).Error; err != nil {
		return model.Group{}, err
	}
	return groupInfo, nil
}
func (r *groupdao) DeleteGroupDao(groupId int) error {
	err := dao.DB.Table("`groups`").Where("group_id=?", groupId).Delete(&model.Group{}).Error
	if err != nil {
		return err
	}
	return nil
}
