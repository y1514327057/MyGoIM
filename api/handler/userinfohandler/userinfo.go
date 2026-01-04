package userinfohandler

import (
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/middleware"
	"MyAPPFGO/model"
	"MyAPPFGO/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 用户信息相关操作
const OSSRUL = "https://zke123.oss-cn-beijing.aliyuncs.com/avatar/"

type UserHandler struct {
	hub *imhub.HubManage
}

func NewUserHandler(hub *imhub.HubManage) *UserHandler {
	return &UserHandler{hub: hub}
}

// 更新头像
func UpdateImage(c *gin.Context) {
	userIdH, exist := c.Get(middleware.ContextUserID)
	userId := userIdH.(int)
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	subimage := c.Query("image")
	image := OSSRUL + subimage
	ok := service.UserInfoService.UpdateImageService(userId, image)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Update Image Failed",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Update Image Successfully",
	})
}

// 更新个人信息
func UpdateProfile(c *gin.Context) {
	var userprofile model.UserProfile
	err := c.ShouldBind(&userprofile)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "请求参数错误",
		})
		return
	}
	userIdH, exist := c.Get(middleware.ContextUserID)
	userId := userIdH.(int)
	if !exist {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	ok := service.UserInfoService.UpdateProfileService(userId, &userprofile)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Update Profile Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Update Profile Successfully",
	})
}
func (h *UserHandler) LogOut(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
	}
	userId := userIdH.(int)
	ok = h.hub.ForceLogOut(userId)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Force Log Out Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Log Out Successfully",
	})
}
func GetUserInfoById(c *gin.Context) {
	curIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	curId := curIdH.(int)
	userIdstr := c.Query("userId")
	userId, err := strconv.Atoi(userIdstr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "String Conver to Int Error",
		})
		return
	}
	userinfo, err := service.UserInfoService.GetUserInfoIdService(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Get UserInfo By Ids Error(GetUserInfoById)",
		})
		return
	}
	//查询好友状态  0不是 1是
	var status int
	friend, err := service.FriendService.GetFriendStatus(curId, userId)
	if err == nil && friend != nil {
		status = 1
	} else if err == nil && friend == nil {
		status = 0
	}
	c.JSON(http.StatusOK, gin.H{
		"data":         userinfo,
		"relationship": status,
	})
}
