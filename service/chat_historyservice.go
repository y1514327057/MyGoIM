package service

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/repository"
)

// 查询聊天记录
type chathistoryservice struct {
}

var ChatHistoryService = new(chathistoryservice)

func (r *chathistoryservice) GetChatHistory(userId int, friendId int) ([]imhub.Message, error) {
	return repository.ChatHistoryDao.GetChatHistoryDao(userId, friendId)
}

func (r *chathistoryservice) GetGroupChatHistory(grouId int, beforetime int64) ([]imhub.Message, error) {
	return repository.ChatHistoryDao.GetGroupChatHistoryDao(grouId, beforetime)
}
