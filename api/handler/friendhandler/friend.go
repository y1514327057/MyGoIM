package friendhandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

/**
好友相关操作
@author Yts
*/

// 添加好友
func GetUserByAccount(c *gin.Context) {
	userIdH, exist := c.Get(middleware.ContextUserID)
	if !exist {
		c.JSON(http.StatusBadRequest, "No Authorization")
	}
	userId := userIdH.(int)
	//获取当前账号信息
	userInfo, err := service.UserInfoService.GetUserInfoIdService(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "No Current User was Found",
		})
	}
	//获取查询的好友账号
	account := c.Query("account")
	//查询用户信息
	friendInfo, err := service.LoginAndRegisterService.GetUserInfoByAccount(account)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "No User was found",
		})
		return
	}
	//TODO 好友申请
	//查看当前用户是否是当前用户的好友
	friend, err := service.FriendService.GetFriendStatus(userId, friendInfo.ID)
	if friend == nil && err == nil {
		//说明没报错就是没好友信息 直接添加
		ok := service.FriendService.SetFriendStatus(userInfo, friendInfo)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "添加好友失败",
			})
			return
		}
		//将用户添加到好友表中
		c.JSON(http.StatusOK, gin.H{
			"msg": "添加好友成功",
		})
	} else if friend != nil && err == nil {
		c.JSON(http.StatusOK, gin.H{
			"msg": "此用户已经是你的好友了",
		})
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something wrong in Server",
		})
	}
}

// 查询好友列表
func GetUserFriends(c *gin.Context) {
	userIdH, exist := c.Get(middleware.ContextUserID)
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	friends, err := service.FriendService.GetFriends(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Get Friends Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg":  "Get Friends Successfully",
		"data": friends,
	})
}
