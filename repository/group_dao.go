package repository

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/model"
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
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
func (r *groupdao) GetGroupInfosDao(uids []int, roles map[int]int) ([]model.Group, error) {
	//查询当前user对每个群的角色
	var groups []model.Group
	err := dao.DB.Table("groups").Where("group_id IN ?", uids).Find(&groups).Error
	if err != nil {
		return nil, err
	}
	for i := range groups {
		groups[i].CurrentRole = roles[groups[i].GroupId]
	}
	return groups, nil
}
func (r *groupdao) GetRolesByGroupIdsDao(userId int, groupIds []int) map[int]int {
	var rolesMap = make(map[int]int)
	type Result struct {
		GroupId int `json:"group_id" gorm:"column:group_id"`
		Role    int `json:"role" gorm:"column:role"`
	}
	var results []Result
	err := dao.DB.Table("groupmembers").Where("user_id=? AND group_id IN ?", userId, groupIds).Find(&results).Error
	if err != nil {
		return map[int]int{}
	}
	//转成map
	for _, res := range results {
		rolesMap[res.GroupId] = res.Role
	}
	return rolesMap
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
	res := dao.DB.Table("groupmembers").Where("user_id=? AND group_id=?", userId, groupId).Select("role").Scan(&role)
	if res.Error != nil {
		return -1, res.Error
	}
	if res.RowsAffected == 0 {
		return -1, nil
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

func (r *groupdao) GetGroupRequestsDao(groupIds []int, rolesMap map[int]int) ([]model.GroupRequest, error) {
	var groupRequests []model.GroupRequest
	err := dao.DB.Table("group_request").Where("group_Id IN ?", groupIds).Find(&groupRequests).Error
	if err != nil {
		return []model.GroupRequest{}, err
	}
	for i := range groupRequests {
		groupRequests[i].CurrentRole = rolesMap[groupRequests[i].GroupId]
	}
	return groupRequests, nil
}
func (r *groupdao) HandleGroupRequestDao(groupRequest model.GroupRequest) error {
	//处理群申请
	//开启事务处理
	return dao.DB.Transaction(func(tx *gorm.DB) error {
		//更新申请表
		res := tx.Table("group_request").
			Where("group_id=? AND user_id=? AND status=0", groupRequest.GroupId, groupRequest.UserId).
			Updates(map[string]interface{}{
				"status":      groupRequest.Status,
				"handle_by":   groupRequest.HandleBy,
				"handle_role": groupRequest.HandleRole,
				"handle_time": time.Now(),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("该请求已被处理")
		}
		//更新群成员表
		if groupRequest.Status == 1 {
			newMember := model.GroupMembers{
				GroupId:  groupRequest.GroupId,
				UserId:   groupRequest.UserId,
				Role:     2,
				JoinedAt: time.Now(),
			}
			if err := tx.Table("groupmembers").Create(&newMember).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
func (r *groupdao) UpdateGroupDao(updateGroup model.UpdateGroup) error {
	err := dao.DB.Table("`groups`").Where("group_id=?", updateGroup.GroupId).Updates(map[string]interface{}{
		"group_name":   updateGroup.GroupName,
		"group_avatar": updateGroup.GroupAvatar,
	}).Error
	if err != nil {
		return err
	}
	return nil
}
func (r *groupdao) QuitGroupDao(ctx context.Context, userId int, groupId int) error {
	err := dao.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Table("groupmembers").Where("group_id=? AND user_id=?", groupId, userId).Delete(model.GroupMembers{}).Error
		if err != nil {
			return err
		}
		//更新会话
		filter := bson.M{
			"user_id":   userId,
			"target_id": groupId,
			"conv_type": "group",
		}
		update := bson.M{
			"$set": bson.M{
				"is_active": -1,
			},
		}
		_, err = dao.MessageDB.Collection("sessionmessage").UpdateOne(ctx, filter, update)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil

}
