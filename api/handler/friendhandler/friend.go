package friendhandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/model"
	"MyAPPFGO/service"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

/**
好友相关操作
@author Yts
*/

// 根据账号查询信息
func SelectFriend(c *gin.Context) {
	var status int
	userIdH, exist := c.Get(middleware.ContextUserID)
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	account := c.Query("account")
	userinfo, err := service.LoginAndRegisterService.GetUserInfoByAccount(account)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "No User Info was Found",
		})
		return
	}
	userinfo.Password = "xxxxxx"
	friend, err := service.FriendService.GetFriendStatus(userId, userinfo.ID)
	if friend != nil && err == nil {
		status = 1
	} else if friend == nil && err == nil {
		status = 0
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something Wrong is in Server",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":   userinfo,
		"status": status,
	})
}

// 申请好友
func RequestFriend(c *gin.Context) {
	var friendreq model.FriendRequest
	err := c.ShouldBind(&friendreq)
	fmt.Println(friendreq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "FriendReq Bind Failed",
		})
		return
	}
	ok := service.FriendService.RequestFriend(&friendreq)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Add Friend Error",
		})
		return
	}
	// TODO发送通知
	c.JSON(http.StatusOK, gin.H{
		"msg": "Add Friend Request is Send",
	})
}

// 查看好友申请
func GetFriendReq(c *gin.Context) {
	userIdH, exist := c.Get(middleware.ContextUserID)
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	friendreqInfo, err := service.FriendService.GetFriendReq(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Get FriendReq Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": friendreqInfo,
	})
}

// 处理好友申请
func DealFriendReq(c *gin.Context) {
	var friendreqhandle model.FriendRequestHandle
	err := c.ShouldBind(&friendreqhandle)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "JSON BIND ERROR",
		})
	}
	userIdH, exist := c.Get(middleware.ContextUserID)
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
	}
	userId := userIdH.(int)
	userInfo, err := service.UserInfoService.GetUserInfoIdService(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "No UserInfo",
		})
		return
	}
	friendInfo, err := service.UserInfoService.GetUserInfoIdService(friendreqhandle.RequestId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "No FriendInfo",
		})
		return
	}
	if friendreqhandle.Action == 0 {
		ok := service.FriendService.RemoveFriendReq(userId, friendInfo.ID)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "Remove Friend Error",
			})
		}
		c.JSON(http.StatusOK, gin.H{
			"msg": "Reject Request Successfully",
		})
		return
	} else {
		ok := service.FriendService.SetFriendStatus(userInfo, friendInfo)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "Add Friend Error",
			})
			return
		}
		ok = service.FriendService.RemoveFriendReq(userId, friendInfo.ID)
		if !ok {
			fmt.Println("Remove Friend Req Error")
		}
		c.JSON(http.StatusOK, gin.H{
			"msg": "Add Friend Successfully",
		})
	}
}

// 删除好友
func DeleteFriend(c *gin.Context) {
	userIdH, exist := c.Get(middleware.ContextUserID)
	if !exist {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
	}
	userId := userIdH.(int)
	friendIdstr := c.Param("friendId")
	friendId, err := strconv.Atoi(friendIdstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No friendId Provide Or Strconv Error",
		})
	}
	ok := service.FriendService.DeleteFriend(c, userId, friendId)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Delete Friend Error",
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Delete Friend Ok",
	})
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
