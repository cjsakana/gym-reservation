package request

import (
	"github.com/golang-jwt/jwt/v4"
	"grs/model/appTypes"
)

// BaseClaims 结构体用于存储基本的用户信息，作为JWT的Claim部分
type BaseClaims struct {
	No     string
	RoleID appTypes.RoleID
}

// JwtCustomClaims 结构体用于存储JWT的自定义Claims，继承自BaseClaims，并包含标准的JWT注册信息
type JwtCustomClaims struct {
	BaseClaims
	jwt.RegisteredClaims // 标准JWT声明，例如过期时间、发行者等
}

// JwtCustomRefreshClaims 结构体用于存储刷新Token的自定义Claims，包含用户ID和标准的JWT注册信息
type JwtCustomRefreshClaims struct {
	No                   string // 学号/工号
	jwt.RegisteredClaims        // 标准JWT声明
}
