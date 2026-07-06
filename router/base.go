package router

import (
	"github.com/gin-gonic/gin"
	"grs/api"
)

type BaseRouter struct {
}

func (b *BaseRouter) InitBaseRouter(Router *gin.RouterGroup) {
	baseRouter := Router.Group("base")
	baseApi := api.ApiGroupApp.BaseApi
	{
		baseRouter.POST("sendEmailVerificationCode", baseApi.SendEmailVerificationCode)
	}
}
