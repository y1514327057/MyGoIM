package loginregisterhandler

import (
	"MyAPPFGO/common/jwtdeal"
	"MyAPPFGO/dto"
	"MyAPPFGO/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 登录处理
func Login(c *gin.Context) {
	var req dto.LoginRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//调用Service层
	userInfo, err := service.LoginAndRegisterService.GetUserInfoByAccount(req.Account)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	//获取token
	token, err := jwtdeal.GenerateToken(userInfo.ID)
	if userInfo.Account == req.Account && userInfo.Password == req.Password {
		c.JSON(http.StatusOK, gin.H{
			"code":  200,
			"msg":   "login success",
			"data":  userInfo,
			"token": token,
		})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "Account Or Password is Wrong",
		})
	}
}

// 注册处理
func Register(c *gin.Context) {
	var req dto.RegisterRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"msg": "Something is wrong",
		})
	}
	//调用Service层
	registerRepo, err := service.LoginAndRegisterService.RegisterUser(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Create Account is wrong!!",
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"msg": "Create Account is Success",
			"data": gin.H{
				"account":  registerRepo.Account,
				"username": registerRepo.Username,
			},
		})
	}
}
