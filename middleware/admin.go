package middleware

import (
	"github.com/gin-gonic/gin"
	"grs/model/appTypes"
	"grs/model/response"
	"grs/xerror"
)

// AdminAuth 是一个中间件，用于检查用户是否具有管理员权限
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从上下文中获取用户的角色ID
		roleID, _ := c.Get("role_id")
		// 检查用户是否为管理员
		if roleID.(appTypes.RoleID) != appTypes.Admin {
			// 如果不是管理员，返回访问被拒绝的响应
			response.Fail(c, xerror.NoPermission)
			// 中止请求处理
			c.Abort()
			return
		}

		// 如果用户是管理员，继续执行后续处理器
		c.Next()
	}
}
