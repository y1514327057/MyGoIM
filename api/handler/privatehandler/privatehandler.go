package privatehandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/service"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
)

func PrivateHistory(c *gin.Context) {
	friendIdstr := c.Query("friendId")
	beforetimestr := c.Query("beforetime")
	var beforetime int64
	var err error
	if beforetimestr == "" {
		beforetime = 0
	} else {
		beforetime, err = strconv.ParseInt(beforetimestr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"msg": "Invalid format in beforetimestr",
			})
			return
		}
	}
	friendId, err := strconv.Atoi(friendIdstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No FriendId Porvided Or Strconv Error",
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
	messages, err := service.PrivateService.GetPrivateHistory(userId, friendId, beforetime)
	if err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something wrong in PrivateService to get History",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": messages,
	})
}
