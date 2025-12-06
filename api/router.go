package api

import (
	"MyAPPFGO/api/handler/friendhandler"
	"MyAPPFGO/api/handler/imhandler"
	"MyAPPFGO/api/handler/loginregisterhandler"
	"MyAPPFGO/api/handler/stshandler"
	"MyAPPFGO/api/handler/userinfohandler"
	"MyAPPFGO/common/imhub"
	"MyAPPFGO/middleware"
	"github.com/gin-gonic/gin"
)

//路由统一注册

func InitRouter(r *gin.Engine, hub *imhub.HubManage) {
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
			//更新头像
			user.PUT("/image", middleware.JWTAuthMiddleware(), userinfohandler.UpdateImage)
			//更新个人资料
			user.PUT("/profile", middleware.JWTAuthMiddleware(), userinfohandler.UpdateProfile)
			//获取客户端连接
			user.GET("/ws", middleware.JWTAuthMiddleware(), func(c *gin.Context) {
				imhandler.ServeWs(hub, c)
			})
			//添加好友列表
			user.GET("/stranger", middleware.JWTAuthMiddleware(), friendhandler.GetUserByAccount)
			//查询好友列表
			user.GET("/addfriend", middleware.JWTAuthMiddleware(), friendhandler.GetUserByAccount)
		}
	}

}
