package initialize

import (
	"go.uber.org/zap"
	"grs/svc"
	"grs/utils"
	"os"
)

// OtherInit 执行其他配置初始化
func OtherInit() {
	// 解析刷新令牌过期时间
	_, err := utils.ParseDuration(svc.Config.Jwt.RefreshTokenExpiryTime)
	if err != nil {
		svc.Log.Error("Failed to parse refresh token expiry time configuration:", zap.Error(err))
		os.Exit(1)
	}

	// 解析访问令牌过期时间
	_, err = utils.ParseDuration(svc.Config.Jwt.AccessTokenExpiryTime)
	if err != nil {
		svc.Log.Error("Failed to parse access token expiry time configuration:", zap.Error(err))
		os.Exit(1)
	}
}
