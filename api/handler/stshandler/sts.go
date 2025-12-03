package stshandler

import (
	"MyAPPFGO/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 生成临时的OSS AccessKey返回给用户
func GetSTS(c *gin.Context) {
	//userId, exist := c.Get(middleware.ContextUserID)
	//if !exist {
	//	c.JSON(http.StatusUnauthorized, gin.H{
	//		"msg": "Authentication context missing",
	//	})
	//	return
	//}
	//_, ok := userId.(int)
	//if !ok {
	//	c.JSON(http.StatusInternalServerError, gin.H{
	//		"msg": "Something wrong in UserId",
	//	})
	//}
	//断言类型
	result, err := service.GenerateSTS()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"msg": "Get OSS-STS Error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})

}
