package service

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/model"
	"MyAPPFGO/repository"
)

type eventservice struct {
}

var EventService = new(eventservice)

func (e *eventservice) SelectMsgStatus(session model.SessionUpdate) ([]imhub.Message, error) {
	return repository.EventDao.SelectMsgStatusDao(session)
}
