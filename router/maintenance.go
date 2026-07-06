package router

import (
	"github.com/gin-gonic/gin"
	"grs/api"
)

type MaintenanceRouter struct{}

func (*MaintenanceRouter) InitMaintenanceRouter(PublicRouter *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	maintenanceAdminRouter := AdminRouter.Group("maintenance")
	maintenancePublicRouter := PublicRouter.Group("maintenance")
	maintenanceApi := api.ApiGroupApp.MaintenanceApi
	{
		maintenanceAdminRouter.POST("", maintenanceApi.Create)
		maintenanceAdminRouter.PUT("", maintenanceApi.Update)
		maintenanceAdminRouter.GET(":id", maintenanceApi.Get)
		maintenanceAdminRouter.DELETE(":id", maintenanceApi.Delete)
	}
	{
		maintenancePublicRouter.POST("find", maintenanceApi.Find)
	}
}
