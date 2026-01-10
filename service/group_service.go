package service

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
	"errors"
)

type groupservice struct {
}

var GroupService = new(groupservice)

// 根据群ID查询 群友ids
func (r *groupservice) GetGroupIds(groupId int) ([]int, error) {
	return repository.GroupDao.GetGroupIdsDao(groupId)
}

// 查询user的群ids
func (r *groupservice) GetGroup(userId int) ([]model.Group, error) {
	return repository.GroupDao.GetGroupDao(userId)
}

// 查询群聊历史聊天记录
func (r *groupservice) GetGroupHistory(groupId int, beforetime int64, userId int) ([]imhub.Message, int, error) {
	messages, err := ChatHistoryService.GetGroupChatHistory(groupId, beforetime)
	if err != nil {
		return nil, -1, err
	}
	uidMap := make(map[int]struct{})
	uidMap[userId] = struct{}{}
	for _, m := range messages {
		uidMap[m.From] = struct{}{}
	}
	uids := make([]int, 0, len(uidMap))
	for id := range uidMap {
		uids = append(uids, id)
	}
	userInfos, err := UserInfoService.GetUsersByIds(uids)
	if err != nil {
		return nil, -1, err
	}
	roles, err := r.GetRolesByIds(uids, groupId)
	if err != nil {
		return nil, -1, err
	}
	userMap := make(map[int]model.UserInfo)
	roleMap := make(map[int]int)
	for _, u := range userInfos {
		userMap[u.ID] = u
	}
	for _, role := range roles {
		roleMap[role.UserId] = role.Role
	}
	for i := range messages {
		uid := messages[i].From
		user := userMap[uid]
		role := roleMap[uid]
		messages[i].UserName = user.Username
		messages[i].AvatarUrl = user.AvatarURL
		messages[i].GroupRole = role
	}
	currentrole := roleMap[userId]
	return messages, currentrole, nil
}

// 查询 users的群角色
func (r *groupservice) GetRolesByIds(uids []int, groupId int) ([]model.GroupMembers, error) {
	return repository.GroupDao.GetRolesByIdsDao(uids, groupId)
}

// 查询 群成员信息
func (r *groupservice) GetGroupMates(groupId int) ([]*model.GroupMembers, error) {
	groupmates, err := repository.GroupDao.GetGroupMateDao(groupId)
	if err != nil {
		return nil, err
	}
	var uids []int
	for _, v := range groupmates {
		uids = append(uids, v.UserId)
	}
	userInfos, err := UserInfoService.GetUsersByIds(uids)
	if err != nil {
		return nil, err
	}
	var uinfos = make(map[int]model.UserInfo)
	for _, v := range userInfos {
		uinfos[v.ID] = v
	}
	for _, m := range groupmates {
		m.UserName = uinfos[m.UserId].Username
		m.AvatarUrl = uinfos[m.UserId].AvatarURL
	}
	return groupmates, nil
}

// 根据群ids查询 群信息
func (r *groupservice) GetGroupInfosByids(uids []int) ([]model.Group, error) {
	return repository.GroupDao.GetGroupInfosDao(uids)
}

// 创建群聊
func (r *groupservice) GenerateGroup(userId int, groupInfo model.GenerateGroup) (model.Group, error) {
	return repository.GroupDao.GenerateGroupDao(userId, groupInfo)
}

// 查询当前用户在群聊中的身份
func (r *groupservice) GetCurrentRole(userId int, groupId int) (int, error) {
	return repository.GroupDao.GetCurrentRoleDao(userId, groupId)
}

// 申请入群的请求
func (r *groupservice) GenerateGroupRequest(groupRequest model.GroupRequest) error {
	exists, err := repository.GroupDao.GetGroupRequestExist(groupRequest)
	if err != nil {
		return nil
	}
	if exists {
		return errors.New("Already Existed")
	}
	err = repository.GroupDao.GenerateGroupRequestDao(groupRequest)
	if err != nil {
		return err
	}
	return nil
}
func (r *groupservice) GetGroupInfoById(groupId int) (model.Group, error) {
	return repository.GroupDao.GetGroupInforByIdDao(groupId)
}
func (r *groupservice) DeleteGroup(groupId int) {
	return repository.GroupDao.DeleteGroupDao(groupId)
}
