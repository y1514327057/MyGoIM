package grouphandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/model"
	"MyAPPFGO/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 查找群聊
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

// 群聊历史记录&首屏加载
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

// 查询群友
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

// 创建群聊
func CreateGroup(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	var generategroup model.GenerateGroup
	if err := c.ShouldBindJSON(&generategroup); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No Valid Request Body Input",
		})
		return
	}
	groupInfo, err := service.GroupService.GenerateGroup(userId, generategroup)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Generate Group Failed",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg":  "Generate Group Successfully",
		"data": groupInfo,
	})
}

// 删除群聊
func DeleteGroup(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
	}
	userId := userIdH.(int)
	roleStr := c.Query("role")
	role, err := strconv.Atoi(roleStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Role Provide,Rejected",
		})
		return
	} else if role != 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "Invalid Role to get Permissions",
		})
		return
	}
	service.GroupService.DeleteGroup(``)

}

// 申请加入群聊
func JoinGroup(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	var groupRequest model.GroupRequest
	if err := c.ShouldBindJSON(&groupRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Valid Request Body Found",
		})
		return
	}
	groupRequest.UserId = userId
	if err := service.GroupService.GenerateGroupRequest(groupRequest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something is wrong in Add Request:" + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Request Send Successfully",
	})
}

// 查看当前群请求
func GetGroupRequest(c *gin.Context) {

}
func GetGroupInfo(c *gin.Context) {
	groupIdstr := c.Query("groupId")
	groupId, err := strconv.Atoi(groupIdstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No GroupId Provided",
		})
		return
	}
	groupInfo, err := service.GroupService.GetGroupInfoById(groupId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something is wrong in Server:" + err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data": groupInfo,
	})
}
