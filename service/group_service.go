package service

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
)

type groupservice struct {
}

var GroupService = new(groupservice)

func (r *groupservice) GetGroupIds(groupId int) ([]int, error) {
	return repository.GroupDao.GetGroupIdsDao(groupId)
}

func (r *groupservice) GetGroup(userId int) ([]model.Group, error) {
	return repository.GroupDao.GetGroupDao(userId)
}

func (r *groupservice) GetGroupHistory(groupId int, beforetime int64) ([]imhub.Message, error) {
	messages, err := ChatHistoryService.GetGroupChatHistory(groupId, beforetime)
	if err != nil {
		return nil, err
	}
	uidMap := make(map[int]struct{})
	for _, m := range messages {
		uidMap[m.From] = struct{}{}
	}
	uids := make([]int, 0, len(uidMap))
	for id := range uidMap {
		uids = append(uids, id)
	}
	userInfos, err := UserInfoService.GetUsersByIds(uids)
	if err != nil {
		return nil, err
	}
	roles, err := r.GetRolesByIds(uids, groupId)
	if err != nil {
		return nil, err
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
	return messages, nil
}

func (r *groupservice) GetRolesByIds(uids []int, groupId int) ([]model.GroupMembers, error) {
	return repository.GroupDao.GetRolesByIdsDao(uids, groupId)
}
