package router

import (
	"github.com/gin-gonic/gin"
	"grs/api"
)

type ReservationRouter struct {
}

func (*ReservationRouter) InitReservationRouter(Router *gin.RouterGroup, AdminRouter *gin.RouterGroup) {
	rezRouter := Router.Group("rez")
	rezApi := api.ApiGroupApp.ReservationApi
	{
		rezRouter.POST("", rezApi.Create)
		rezRouter.PUT("", rezApi.Update)
		rezRouter.GET("findByNo", rezApi.FindByNo)
		rezRouter.POST("findAll", rezApi.FindAll)
		rezRouter.GET(":id", rezApi.Get)
		rezRouter.GET("first", rezApi.First)
		rezRouter.POST("getReservationCountsByWeek", rezApi.GetReservationCountsByWeek)
	}
}
