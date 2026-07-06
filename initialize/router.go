package initialize

import (
	"github.com/gin-gonic/gin"
	"grs/middleware"
	"grs/router"
	"grs/svc"
	"net/http"
)

// InitRouter 初始化路由
func InitRouter() *gin.Engine {
	// 设置gin模式
	gin.SetMode(svc.Config.System.Env)
	Router := gin.Default()
	// 使用日志记录中间件
	Router.Use(middleware.GinLogger(), middleware.GinRecovery(true), middleware.CORSMiddleware())

	// 将指定目录下的文件提供给客户端
	// "uploads" 是URL路径前缀，http.Dir("uploads")是实际文件系统中存储文件的目录
	Router.StaticFS(svc.Config.Upload.Path, http.Dir(svc.Config.Upload.Path))

	// 创建路由组
	routerGroup := router.RouterGroupApp

	publicGroup := Router.Group(svc.Config.System.RouterPrefix)
	privateGroup := Router.Group(svc.Config.System.RouterPrefix)
	privateGroup.Use(middleware.JWTAuth())

	adminGroup := Router.Group(svc.Config.System.RouterPrefix)
	adminGroup.Use(middleware.JWTAuth()).Use(middleware.AdminAuth())

	// 基础
	{
		routerGroup.InitBaseRouter(publicGroup)
	}
	// 用户
	{
		routerGroup.InitUserRouter(privateGroup, publicGroup, adminGroup)
		routerGroup.InitReservationRouter(privateGroup, adminGroup)
	}
	// 管理员
	{
		routerGroup.InitVenueRouter(publicGroup, adminGroup)
		routerGroup.InitVenueTypeRouter(publicGroup, adminGroup)
		routerGroup.InitMaintenanceRouter(publicGroup, adminGroup)
		routerGroup.InitWebsiteRouter(publicGroup, adminGroup)
	}
	return Router
}
