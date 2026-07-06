package router

import (
	"github.com/gin-gonic/gin"
	"grs/api"
)

type VenueTypeRouter struct{}

func (*VenueTypeRouter) InitVenueTypeRouter(PublicRouter *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	venueTypePublicRouter := PublicRouter.Group("venueType")
	venueTypeAdminRouter := AdminRouter.Group("venueType")
	venueTypeApi := api.ApiGroupApp.VenueTypeApi
	{
		venueTypePublicRouter.GET("", venueTypeApi.FindVenueType)
	}
	{
		venueTypeAdminRouter.POST("", venueTypeApi.Create)
		venueTypeAdminRouter.PUT("", venueTypeApi.Update)
		venueTypeAdminRouter.DELETE(":id", venueTypeApi.Delete)
	}
}
