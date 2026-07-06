package build

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"grs/initialize"
	"grs/svc"
)

type server interface {
	ListenAndServe() error
}

// RunServer 用于启动服务器
func RunServer() {
	gin.SetMode(gin.DebugMode)

	addr := svc.Config.System.Addr()
	Router := initialize.InitRouter()

	// 初始化服务器并启动
	s := initServer(addr, Router)
	svc.Log.Info("server run success on ", zap.String("address", addr))
	svc.Log.Error(s.ListenAndServe().Error())
}
