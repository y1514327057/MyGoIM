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
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	var sessionupdate model.SessionUpdate
	var conversationId string
	if err := c.ShouldBind(&sessionupdate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	if sessionupdate.ConvType == "private" {
		from := sessionupdate.UserId
		to := sessionupdate.TargetId
		if from > to {
			from, to = to, from
		}
		conversationId = "p:" + strconv.Itoa(from) + "_" + strconv.Itoa(to)
		dao.RDB.Set(context.TODO(), "active:"+strconv.Itoa(sessionupdate.UserId), conversationId, 2*time.Minute)
	} else if sessionupdate.ConvType == "group" {
		key := "group_active:" + strconv.Itoa(sessionupdate.TargetId)
		dao.RDB.SAdd(context.TODO(), key, sessionupdate.UserId)
		dao.RDB.Expire(context.TODO(), key, 2*time.Minute)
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
	if sessionupdate.ConvType == "private" {
		c.JSON(http.StatusOK, gin.H{
			"msg": "Update Session Successfully",
		})
	} else if sessionupdate.ConvType == "group" {
		role, err := service.GroupService.GetCurrentRole(userId, sessionupdate.TargetId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "Get Current Role Error",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"msg":         "Update Session Successfully",
			"currentrole": role,
		})
	}
}
func LeaveSession(c *gin.Context) {
	var sessionleave model.SessionUpdate
	if err := c.ShouldBind(&sessionleave); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	var conversationId string
	if sessionleave.ConvType == "private" {
		conversationId = "active:" + strconv.Itoa(userId)
		dao.RDB.Del(context.TODO(), conversationId)
	} else if sessionleave.ConvType == "group" {
		conversationId = "group_active:" + strconv.Itoa(sessionleave.TargetId)
		dao.RDB.SRem(context.TODO(), conversationId, sessionleave.UserId)
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "User:" + strconv.Itoa(sessionleave.UserId) + "Leaved",
	})
}
