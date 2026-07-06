package router

import (
	"github.com/gin-gonic/gin"
	"grs/api"
)

type VenueRouter struct{}

func (*VenueRouter) InitVenueRouter(PublicRouter *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	venuePublicRouter := PublicRouter.Group("venue")
	venueAdminRouter := AdminRouter.Group("venue")
	venueApi := api.ApiGroupApp.VenueApi
	{
		venuePublicRouter.GET(":venue_types_id", venueApi.FindVenues)
		venuePublicRouter.GET("", venueApi.GetVenueInfoById)
	}
	{
		venueAdminRouter.POST("", venueApi.Create)
		//venueAdminRouter.PUT("", venueApi.Update)
		venueAdminRouter.DELETE(":id", venueApi.Delete)
	}
}
