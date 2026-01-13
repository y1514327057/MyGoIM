package service

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
	"context"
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
	//查询当前用户在group中的role
	groups, err := repository.GroupDao.GetGroupDao(userId)
	if err != nil {
		return []model.Group{}, err
	}
	var groupIds = make([]int, 0, len(groups))
	for _, g := range groups {
		groupIds = append(groupIds, g.GroupId)
	}
	roles := GroupService.GetRolesByGroupIds(userId, groupIds)
	for i := range groups {
		groups[i].CurrentRole = roles[groups[i].GroupId]
	}
	return groups, nil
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
func (r *groupservice) GetGroupInfosByids(uids []int, roles map[int]int) ([]model.Group, error) {
	return repository.GroupDao.GetGroupInfosDao(uids, roles)
}

// 查询当前用户在已加入群中的role
func (r *groupservice) GetRolesByGroupIds(userId int, groupIds []int) map[int]int {
	return repository.GroupDao.GetRolesByGroupIdsDao(userId, groupIds)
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

// 通过Id获取群信息
func (r *groupservice) GetGroupInfoById(userId int, groupId int) (model.Group, error) {
	groupInfo, err := repository.GroupDao.GetGroupInforByIdDao(groupId)
	if err != nil {
		return model.Group{}, err
	}
	//查看自己的角色 如果没有就是-1
	role, err := repository.GroupDao.GetCurrentRoleDao(userId, groupId)
	if err != nil {
		return model.Group{}, err
	}
	groupInfo.CurrentRole = role
	return groupInfo, nil
}

// 删除群聊
func (r *groupservice) DeleteGroup(groupId int) error {
	return repository.GroupDao.DeleteGroupDao(groupId)
}

// 查询群申请请求
func (r *groupservice) GetGroupRequests(groupIds []int, rolesMap map[int]int) ([]model.GroupRequest, error) {
	groupRequests, err := repository.GroupDao.GetGroupRequestsDao(groupIds, rolesMap)
	if err != nil {
		return nil, err
	}
	if len(groupRequests) == 0 {
		return []model.GroupRequest{}, nil
	}
	//查询群信息和申请人信息
	groupInfos, err := r.GetGroupInfosByids(groupIds, rolesMap)
	if err != nil {
		return nil, err
	}
	//获取申请人信息
	uidMap := make(map[int]interface{})
	var uids []int
	for _, group := range groupRequests {
		if _, ok := uidMap[group.UserId]; !ok {
			uidMap[group.UserId] = struct{}{}
			uids = append(uids, group.UserId)
		}
	}
	//获取处理人信息 添加到->uids
	handleMap := make(map[int]interface{})
	for _, group := range groupRequests {
		if _, ok := handleMap[group.HandleBy]; !ok {
			handleMap[group.HandleBy] = struct{}{}
			uids = append(uids, group.HandleBy)
		}
	}
	userInfos, err := repository.UserInfoDao.GetUsersByIdsDao(uids)
	if err != nil {
		return []model.GroupRequest{}, nil
	}
	//映射为Map
	groupMap := make(map[int]model.Group)
	userMap := make(map[int]model.UserInfo)
	for _, groupInfo := range groupInfos {
		groupMap[groupInfo.GroupId] = groupInfo
	}
	for _, userInfo := range userInfos {
		userMap[userInfo.ID] = userInfo
	}
	for i := range groupRequests {
		group := &groupRequests[i]
		group.GroupName = groupMap[group.GroupId].GroupName
		group.GroupAvatar = groupMap[group.GroupId].GroupAvatar
		group.UserName = userMap[group.UserId].Username
		group.UserAvatar = userMap[group.UserId].AvatarURL
		group.HandleName = userMap[group.HandleBy].Username
	}
	return groupRequests, nil
}

// 处理好友请求
func (r *groupservice) HandleGroupRequest(groupRequest model.GroupRequest) error {
	return repository.GroupDao.HandleGroupRequestDao(groupRequest)
}

// 更新群信息
func (r *groupservice) UpdateGroup(updateGroup model.UpdateGroup) error {
	return repository.GroupDao.UpdateGroupDao(updateGroup)
}

// 退出群聊
func (r *groupservice) QuitGroup(ctx context.Context, userId int, groupId int) error {
	return repository.GroupDao.QuitGroupDao(ctx, userId, groupId)
}
