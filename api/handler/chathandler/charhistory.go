package chathandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func ChatHistory(c *gin.Context) {
	userIdH, exist := c.Get(middleware.ContextUserID)
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)

	friendIdstr := c.Query("friendId")
	friendId, err := strconv.Atoi(friendIdstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "friend No provide Or ParseInt Error",
		})
	}
	chat, err := service.ChatHistoryService.GetChatHistory(userId, int(friendId))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Select ChatHistoryError",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": chat,
	})
}
