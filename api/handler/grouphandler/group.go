package grouphandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func GetGroup(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	groups, err := service.GroupService.GetGroup(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "DAO Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": groups,
	})
}

func GroupHistory(c *gin.Context) {
	userIdstr, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdstr.(int)
	groupIdStr := c.Query("groupId")
	beforetimeStr := c.Query("beforetime")
	groupId, err := strconv.Atoi(groupIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No GroupId Provide",
		})
		return
	}
	var beforetime int64
	if beforetimeStr == "" {
		beforetime = 0
	} else {
		beforetime, err = strconv.ParseInt(beforetimeStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"msg": "Invalid Format beforetime",
			})
			return
		}
	}
	messages, currentrole, err := service.GroupService.GetGroupHistory(groupId, beforetime, userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "FirstScreenLoading Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":        messages,
		"currentRole": currentrole,
	})
}
func GetGroupMates(c *gin.Context) {
	groupIdstr := c.Query("groupId")
	groupId, err := strconv.Atoi(groupIdstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No GroupId Provided",
		})
		return
	}
	groupmatesInfo, err := service.GroupService.GetGroupMates(groupId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something wrong in Dao to GetGroupMates",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": groupmatesInfo,
	})
}
