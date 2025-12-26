package sessionhandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/model"
	"MyAPPFGO/service"
	"github.com/gin-gonic/gin"
	"net/http"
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
	if err := c.ShouldBind(&sessionupdate); err != nil {
		return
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
