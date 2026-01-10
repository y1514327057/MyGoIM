package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 群聊角色认证中间件
func RoleAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		//群请求会携带Role,对Role进行判断认证
		roleStr := c.Query("role")
		role, err := strconv.Atoi(roleStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "Something is wrong in Server",
			})
			c.Abort()
			return
		} else if err == nil {
			if role != 0 {
				c.JSON(http.StatusForbidden, gin.H{
					"msg": "No Valid Role Provided",
				})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
