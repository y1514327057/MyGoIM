package service

import (
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
)

type sessionservice struct {
}

var SessionService = new(sessionservice)

func (r *sessionservice) GetSessionList(userId int) ([]model.SessionMsg, error) {
	messsages, err := repository.SessionDao.GetSessionListDao(userId)
	if err != nil {
		return nil, err
	}
	var privateUserIds = make(map[int]struct{})
	var groupIds = make(map[int]struct{})
	for _, v := range messsages {
		if v.ConvType == "private" {
			privateUserIds[v.TargetId] = struct{}{}
		} else if v.ConvType == "group" {
			groupIds[v.TargetId] = struct{}{}
		}
	}
	//Get Map of private & group
	privateuids := make([]int, 0, len(privateUserIds))
	for id := range privateUserIds {
		privateuids = append(privateuids, id)
	}
	groupids := make([]int, 0, len(groupIds))
	for id := range groupIds {
		groupids = append(groupids, id)
	}
	var userInfos []model.UserInfo
	if len(privateuids) > 0 {
		userInfos, err = UserInfoService.GetUsersByIds(privateuids)
		if err != nil {
			return nil, err
		}
	}
	var groupInfos []model.Group
	if len(groupids) > 0 {
		groupInfos, err = GroupService.GetGroupInfosByids(groupids)
		if err != nil {
			return nil, err
		}
	}
	userMap := make(map[int]model.UserInfo, len(userInfos))
	groupMap := make(map[int]model.Group, len(groupInfos))
	for _, u := range userInfos {
		userMap[u.ID] = u
	}
	for _, g := range groupInfos {
		groupMap[g.GroupId] = g
	}
	for idx := range messsages {
		msg := &messsages[idx]
		if msg.ConvType == "private" {
			if u, ok := userMap[msg.TargetId]; ok {
				msg.AvatarUrl = u.AvatarURL
				msg.UserName = u.Username
			}
		} else if msg.ConvType == "group" {
			if g, ok := groupMap[msg.TargetId]; ok {
				msg.AvatarUrl = g.GroupAvatar
				msg.UserName = g.GroupName
			}
		}
	}
	return messsages, nil
}
func (r *sessionservice) UpdateSession(session model.SessionUpdate) bool {
	return repository.SessionDao.UpdateSessionDao(session)
}
