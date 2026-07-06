package middleware

import (
	"errors"
	"github.com/gin-gonic/gin"
	"grs/model/database"
	"grs/model/request"
	"grs/model/response"
	"grs/service"
	"grs/utils"
	"grs/xerror"
	"strconv"
)

var jwtService = service.ServiceGroupApp.JwtService

// JWTAuth 是一个中间件函数，验证请求中的JWT token是否合法
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {

		// 获取请求中的Access Token和Refresh Token
		accessToken := utils.GetAccessToken(c)
		refreshToken := utils.GetRefreshToken(c)

		// 防止用户退出后清空了 refreshToken，但是 accessToken 还未过期，被人截取到 accessToken
		// 只用 accessToken 来请求，不带 refreshToken
		if refreshToken == "" || jwtService.ExitsInInvalidJWTList(refreshToken) {
			utils.ClearRefreshToken(c)
			response.Fail(c, xerror.NoAuth)
			c.Abort() // 终止请求的后续处理
			return
		}

		// 创建一个JWT实例，用于后续的token解析与验证
		j := utils.NewJWT()

		// 解析Access Token
		claims, err := j.ParseAccessToken(accessToken)
		if err != nil {
			// 如果解析失败并且Access Token为空或过期
			if accessToken == "" || errors.Is(err, utils.TokenExpired) {

				// 尝试解析Refresh Token
				refreshClaims, err := j.ParseRefreshToken(refreshToken)

				if err != nil {
					// 如果Refresh Token也无法解析，清除Refresh Token并返回未授权错误
					utils.ClearRefreshToken(c)

					response.Fail(c, xerror.NoAuth)
					c.Abort()
					return
				}

				// 如果Refresh Token有效，通过其UserID获取用户信息
				userModel := database.UserModel{}
				roleId, err := userModel.GetRoleIDByNo(refreshClaims.No)
				if err != nil {
					// 如果没有找到该用户，清除Refresh Token并返回未授权错误
					utils.ClearRefreshToken(c)

					response.Fail(c, xerror.NoAuth)
					c.Abort()
					return
				}

				// 使用Refresh Token的用户信息创建一个新的Access Token的Claims
				newAccessClaims := j.CreateAccessClaims(request.BaseClaims{
					No:     refreshClaims.No,
					RoleID: roleId,
				})

				// 创建新的Access Token
				newAccessToken, err := j.CreateAccessToken(newAccessClaims)
				if err != nil {
					// 如果生成新的Access Token失败，清除Refresh Token并返回未授权错误
					utils.ClearRefreshToken(c)
					response.Fail(c, xerror.NoAuth)
					c.Abort()
					return
				}

				// 将新的Access Token和过期时间添加到响应头中
				c.Header("new-access-token", "Bearer "+newAccessToken)
				c.Header("new-access-expires-at", strconv.FormatInt(newAccessClaims.ExpiresAt.Unix(), 10))

				// 将新的Claims信息存入Context，供后续使用
				c.Set("no", refreshClaims.No)
				c.Set("role_id", roleId)
				c.Next() // 继续后续的处理
				return
			}

			// 如果Access Token无效且不满足刷新条件，清除Refresh Token并返回未授权错误
			utils.ClearRefreshToken(c)
			response.Fail(c, xerror.NoAuth)
			c.Abort()
			return
		}

		// 如果Access Token合法，将其Claims信息存入Context
		c.Set("no", claims.No)
		c.Set("role_id", claims.RoleID)
		c.Next() // 继续后续的处理
	}
}
