package xerror

import (
	"grs/model/appTypes"
	"net/http"
)

const (
	tokenGenerateFailCode = 1000 + iota
)

var (
	FailBindJSON      = appTypes.New(http.StatusBadRequest, "无法解析参数")
	ParamEmpty        = appTypes.New(http.StatusBadRequest, "参数为空，请重试")
	NoAuth            = appTypes.New(http.StatusUnauthorized, "登录已过期，请重新登录")
	TokenGenerateFail = appTypes.New(tokenGenerateFailCode, "token 生成失败，请重新登录")
	ParamError        = appTypes.New(http.StatusBadRequest, "警告，参数错误，勿要攻击网站")
	NoPermission      = appTypes.New(http.StatusForbidden, "警告，权限不足")
)
