package sessionhandler

import (
	"MyAPPFGO/dao"
	"MyAPPFGO/event"
	"MyAPPFGO/middleware"
	"MyAPPFGO/model"
	"MyAPPFGO/service"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetSessionList(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	messages, err := service.SessionService.GetSessionList(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something Wrong in SessionService to GetSessionList",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": messages,
	})
}
func UpdateSession(c *gin.Context) {
	var sessionupdate model.SessionUpdate
	var conversationId string
	if err := c.ShouldBind(&sessionupdate); err != nil {
		return
	}
	if sessionupdate.ConvType == "private" {
		from := sessionupdate.UserId
		to := sessionupdate.TargetId
		if from > to {
			from, to = to, from
		}
		conversationId = "p:" + strconv.Itoa(from) + "_" + strconv.Itoa(to)
		dao.RDB.Set(context.TODO(), "active:"+strconv.Itoa(sessionupdate.UserId), conversationId, 30*time.Minute)
	} else if sessionupdate.ConvType == "group" {
		key := "group_active:" + strconv.Itoa(sessionupdate.TargetId)
		dao.RDB.SAdd(context.TODO(), key, sessionupdate.UserId, 30*time.Minute)
	}
	//Publish
	messages, err := service.EventService.SelectMsgStatus(sessionupdate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err,
		})
		fmt.Println("SelectMsgStatus Error: ", err)
		return
	}
	if len(messages) > 0 {
		fmt.Println("Publish Start ...")
		event.EventBus.Publish("refresh", messages)
	}
	if !service.SessionService.UpdateSession(sessionupdate) {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something Wrong in Update Session",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Update Session Successfully",
	})
}
