package grouphandler

import (
	"MyAPPFGO/middleware"
	"MyAPPFGO/model"
	"MyAPPFGO/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 加载群聊列表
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
		return
	}
	userId := userIdH.(int)
	groupIdStr := c.Query("groupId")
	groupId, err := strconv.Atoi(groupIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No GroupId Provided",
		})
		return
	}
	role, err := service.GroupService.GetCurrentRole(userId, groupId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something is wrong in Server",
		})
		return
	}
	if role == 0 {
		err = service.GroupService.DeleteGroup(groupId)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "Delete Group Failed",
			})
			return
		}
	} else {
		c.JSON(http.StatusForbidden, gin.H{
			"msg": "User's Role is Not the Owner of the group",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Delete Group Successfully",
	})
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
	//TODO发送成功,启动事件监听机制去通知用户
	c.JSON(http.StatusOK, gin.H{
		"msg": "Request Send Successfully",
	})
}

// 查看群申请请求
func GetGroupRequest(c *gin.Context) {
	//只有群主群管理才能收到这个
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	//获取当前userId的所有groups
	groups, err := service.GroupService.GetGroup(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something is wrong in GetGroup",
		})
		return
	}
	var groupids []int
	for _, g := range groups {
		groupids = append(groupids, g.GroupId)
	}
	//根据群ids去查询在群里的所有role
	rolesMap := service.GroupService.GetRolesByGroupIds(userId, groupids)
	//管理的群的ids
	var adminGroupIds []int
	for groupId, role := range rolesMap {
		if role == 0 || role == 1 {
			adminGroupIds = append(adminGroupIds, groupId)
		}
	}
	var groupRequests []model.GroupRequest
	if len(adminGroupIds) > 0 {
		groupRequests, err = service.GroupService.GetGroupRequests(adminGroupIds, rolesMap)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "Something is wrong in Server(GetGroupRequests)",
			})
			return
		}
	} else {
		groupRequests = []model.GroupRequest{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data": groupRequests,
	})
}

// 处理群聊请求
func DealGroupRequests(c *gin.Context) {
	var groupRequest model.GroupRequest
	if err := c.ShouldBindJSON(&groupRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Request Body Provided",
		})
		return
	}
	//处理请求
	if err := service.GroupService.HandleGroupRequest(groupRequest); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Insert Group New Members Error(UpdateGroupMembers)" + err.Error(),
		})
		return
	}
	//Return Response
	if groupRequest.Status == 1 {
		c.JSON(http.StatusOK, gin.H{"msg": "Add Group Successfully"})
	} else {
		c.JSON(http.StatusOK, gin.H{"msg": "Add Group was Failed due to Reject"})
	}
}

// 搜索群信息
func GetGroupInfo(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	groupIdstr := c.Query("groupId")
	groupId, err := strconv.Atoi(groupIdstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No GroupId Provided",
		})
		return
	}
	groupInfo, err := service.GroupService.GetGroupInfoById(userId, groupId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Something is wrong in Server:" + err.Error(),
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data": groupInfo,
	})
}

// 更新群信息
func UpdateGroup(c *gin.Context) {
	var updateGroup model.UpdateGroup
	if err := c.ShouldBindJSON(&updateGroup); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No Update Info Provided Or Bind JSON Failed",
		})
		return
	}
	err := service.GroupService.UpdateGroup(updateGroup)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Update Group Error:" + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Update Group Info Successfully",
	})
}

// 退出群聊
func QuitGroup(c *gin.Context) {
	userIdH, ok := c.Get(middleware.ContextUserID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"msg": "No Authorization",
		})
		return
	}
	userId := userIdH.(int)
	groupIdStr := c.Query("groupId")
	groupId, err := strconv.Atoi(groupIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "No groupId Provided",
		})
		return
	}
	err = service.GroupService.QuitGroup(c, userId, groupId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Quit Group Opteration Failed",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"msg": "Quit Group Successfully:" + groupIdStr,
	})
}
