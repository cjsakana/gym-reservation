package router

import (
	"github.com/gin-gonic/gin"
	"grs/api"
)

type UserRouter struct {
}

func (u *UserRouter) InitUserRouter(Router *gin.RouterGroup, PublicRouter *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	userRouter := Router.Group("user")
	userPublicRouter := PublicRouter.Group("user")
	userLoginRouter := PublicRouter.Group("user")
	userAdminRouter := AdminRouter.Group("user")
	userApi := api.ApiGroupApp.UserApi
	{
		userRouter.DELETE("", userApi.Logout)
		userRouter.PUT("resetPassword", userApi.UserResetPassword)
		userRouter.GET("", userApi.UserInfo)
		userRouter.PUT("changeInfo", userApi.UserChangeInfo)
	}
	{
		userPublicRouter.POST("forgotPassword", userApi.ForgotPassword)
	}
	{
		userLoginRouter.POST("", userApi.RegisterUserByEmail)
		userLoginRouter.POST("login", userApi.Login)
	}
	{
		userLoginRouter.POST("adminLogin", userApi.AdminLogin)
		userAdminRouter.POST("list", userApi.FindUsers)
	}
}
