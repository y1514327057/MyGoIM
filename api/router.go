package api

import (
	"MyAPPFGO/api/handler/loginregisterhandler"
	"MyAPPFGO/api/handler/stshandler"
	"MyAPPFGO/middleware"
	"github.com/gin-gonic/gin"
)

//路由统一注册

func InitRouter(r *gin.Engine) {
	//创建路由组
	apiGroup := r.Group("/api")
	{
		//登陆注册
		user := apiGroup.Group("/user")
		{
			//登录
			user.POST("/login", loginregisterhandler.Login)
			//注册
			user.POST("/register", loginregisterhandler.Register)
			//生成STS OSS AccessKey
			user.POST("/osssts", middleware.JWTAuthMiddleware(), stshandler.GetSTS)
		}
	}

}
