package router

import (
	"github.com/gin-gonic/gin"
	"grs/api"
)

type WebsiteRouter struct{}

func (*WebsiteRouter) InitWebsiteRouter(PublicRouter *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	websitePublicRouter := PublicRouter.Group("website")
	//websiteAdminRouter := AdminRouter.Group("website")
	websiteApi := api.ApiGroupApp.WebsiteApi

	{
		websitePublicRouter.GET("", websiteApi.Get)
	}
}
