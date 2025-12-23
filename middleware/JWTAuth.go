package middleware

import (
	"MyAPPFGO/common/jwtdeal"
	"github.com/gin-gonic/gin"
	"net/http"
)

const ContextUserID = "userID"

// JWT鉴权中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		//读取请求中的token
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"msg": "No Token	 Provided，Please Login",
			})
			c.Abort()
			return
		}
		claims, err := jwtdeal.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"msg": "Token Parse Error",
			})
			c.Abort()
			return
		}
		//TODO 是否有必要将userID换成字符串？
		c.Set(ContextUserID, claims.UserID)
		c.Next()
	}
}
