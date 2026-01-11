package api

import (
	"MyAPPFGO/api/handler/chathandler"
	"MyAPPFGO/api/handler/friendhandler"
	"MyAPPFGO/api/handler/grouphandler"
	"MyAPPFGO/api/handler/imhandler"
	"MyAPPFGO/api/handler/loginregisterhandler"
	"MyAPPFGO/api/handler/privatehandler"
	"MyAPPFGO/api/handler/searchhandler"
	"MyAPPFGO/api/handler/sessionhandler"
	"MyAPPFGO/api/handler/stshandler"
	"MyAPPFGO/api/handler/userinfohandler"
	"MyAPPFGO/global"
	"MyAPPFGO/middleware"

	"github.com/gin-gonic/gin"
)

//路由统一注册

func InitRouter(r *gin.Engine, app *global.App) {
	//全局中间件
	r.Use(middleware.CrosAuthMiddleware())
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

			auth := user.Group("", middleware.JWTAuthMiddleware())
			{
				//生成STS OSS AccessKey
				auth.POST("/osssts", stshandler.GetSTS)
				//更新头像
				auth.PUT("/image", userinfohandler.UpdateImage)
				//更新个人资料
				auth.PUT("/profile", userinfohandler.UpdateProfile)
				//客户端连接
				auth.GET("/ws", func(c *gin.Context) {
					imhandler.ServeWs(app.Hub, c)
				})
				//退出账号
				auth.POST("/logout", app.Uhandler.LogOut)
				//根据账号查询信息
				auth.GET("/account", friendhandler.SelectFriend)
				//根据Id查询信息
				auth.GET("/userinfo", userinfohandler.GetUserInfoById)
				//添加好友
				auth.POST("/addfriend", friendhandler.RequestFriend)
				//查看好友申请
				auth.GET("/getfriend", friendhandler.GetFriendReq)
				//处理好友申请
				auth.POST("/dealfriend", friendhandler.DealFriendReq)
				//删除好友
				auth.DELETE("/friend/:friendId", friendhandler.DeleteFriend)
				//好友列表
				auth.GET("/friends", friendhandler.GetUserFriends)
				//查询聊天记录
				auth.GET("/chathistory", chathandler.ChatHistory)
				//=============================================================
				//加载群列表
				auth.GET("/group", grouphandler.GetGroup)
				//查询群信息
				auth.GET("/getgroup", grouphandler.GetGroupInfo)
				//创建群聊
				auth.POST("/creategroup", grouphandler.CreateGroup)
				//申请加入群聊
				auth.POST("/joingroup", grouphandler.JoinGroup)
				//查看群聊请求
				auth.GET("/getgrouprequest", grouphandler.GetGroupRequest)
				//处理群聊申请
				auth.POST("/handlegrouprequest", grouphandler.DealGroupRequests)
				//更新群聊申请
				auth.POST("/updategroup", grouphandler.UpdateGroup)
				//删除群聊
				auth.POST("/deletegroup", grouphandler.DeleteGroup)
				//退出群聊
				auth.POST("/quitgroup", grouphandler.QuitGroup)
				//=================================================================
				//历史查询&首屏加载 Group
				auth.GET("/grouphistory", grouphandler.GroupHistory)
				//历史查询&首屏加载 Private
				auth.GET("/privatehistory", privatehandler.PrivateHistory)
				//查询所有群友
				auth.GET("/groupmates", grouphandler.GetGroupMates)
				//拉取会话列表
				auth.GET("/sessionlist", sessionhandler.GetSessionList)
				//点进一个会话
				auth.POST("/updatesession", sessionhandler.UpdateSession)
				//退出一个会话
				auth.POST("/leavesession", sessionhandler.LeaveSession)
				//TODO 漫画动漫
				auth.GET("/search", searchhandler.Search)
			}
		}
	}
}
