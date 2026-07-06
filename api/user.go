package api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"grs/model/appTypes"
	"grs/model/database"
	"grs/model/request"
	"grs/model/response"
	"grs/svc"
	"grs/utils"
	"grs/xerror"
	"strconv"
	"strings"
	"time"
)

type UserApi struct {
}

// RegisterUserByEmail 注册
func (userApi *UserApi) RegisterUserByEmail(c *gin.Context) {
	var req request.RegisterUserByEmailReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	if !utils.CheckVerificationCode(c, req.VerificationCode, req.Email) {
		response.Fail(c, xerror.VerificationCodeInvalid)
		return
	}

	isRight := false
	// TODO 学校邮箱与学号之间的关系
	isRight = true

	if !isRight {
		svc.Log.Error("Failed to register user:", zap.Error(err))
		response.Fail(c, err)
		return
	}
	req.Password = strings.TrimSpace(req.Password)
	u := &database.User{
		No:       req.No,
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
		RoleID:   appTypes.Student,
	}

	user, err := userService.Register(u)
	if err != nil {
		svc.Log.Error("Failed to register user:", zap.Error(err))
		response.Fail(c, err)
		return
	}
	_ = baseService.DelEmailVerificationCode(c, user.Email)
	// 注册成功后，生成 token 并返回
	userApi.TokenNext(c, *user)
}

// AdminLogin 管理员登录
func (userApi *UserApi) AdminLogin(c *gin.Context) {
	var req request.LoginByEmailReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}
	req.Password = strings.TrimSpace(req.Password)
	user, err := userService.EmailLogin(req.Email, req.Password)
	if err != nil {
		response.Fail(c, err)
		return
	}
	if user.RoleID != appTypes.Admin {
		response.Fail(c, xerror.NoPermission)
		return
	}
	// 登录成功后生成 token
	userApi.TokenNext(c, *user)
}

// Login 登录接口，根据不同的登录方式调用不同的登录方法
func (userApi *UserApi) Login(c *gin.Context) {
	switch c.Query("flag") {
	case "email":
		userApi.EmailLogin(c)
	//case "qq":
	//	userApi.QQLogin(c)
	default:
		userApi.EmailLogin(c)
	}
}

// EmailLogin 邮箱登录
func (userApi *UserApi) EmailLogin(c *gin.Context) {
	var req request.LoginByEmailReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}
	req.Password = strings.TrimSpace(req.Password)
	user, err := userService.EmailLogin(req.Email, req.Password)
	if err != nil {
		response.Fail(c, err)
		return
	}
	// 登录成功后生成 token
	userApi.TokenNext(c, *user)
}

func (userApi *UserApi) TokenNext(c *gin.Context, user database.User) {
	const (
		GrsUserNo = "grs:user:no:%s"
		Bearer    = "Bearer "
	)
	key := fmt.Sprintf(GrsUserNo, user.No)

	baseClaims := request.BaseClaims{
		No:     user.No,
		RoleID: user.RoleID,
	}

	j := utils.NewJWT()

	// 创建访问令牌
	accessClaims := j.CreateAccessClaims(baseClaims)
	accessToken, err := j.CreateAccessToken(accessClaims)
	if err != nil {
		svc.Log.Error("Failed to get accessToken:", zap.Error(err))
		response.Fail(c, xerror.TokenGenerateFail)
		return
	}

	// 创建刷新令牌
	refreshClaims := j.CreateRefreshClaims(baseClaims)
	refreshToken, err := j.CreateRefreshToken(refreshClaims)
	if err != nil {
		svc.Log.Error("Failed to get refreshToken:", zap.Error(err))
		response.Fail(c, xerror.TokenGenerateFail)
		return
	}

	// 是否开启了多地点登录拦截
	if !svc.Config.System.UseMultipoint {
		// 设置刷新令牌并返回
		utils.SetRefreshToken(c, Bearer+refreshToken, int(refreshClaims.ExpiresAt.Unix()-time.Now().Unix()))
		c.Set("no", user.No)
		response.OkWithDetailed(c, response.Login{
			User: response.UserResp{
				CreatedAt: user.CreatedAt,
				No:        user.No,
				Email:     user.Email,
				Username:  user.Username,
				Avatar:    user.Avatar,
			},
			AccessToken:          Bearer + accessToken,
			AccessTokenExpiresAt: accessClaims.ExpiresAt.Unix() * 1000,
		}, "Successful login")
		return
	}

	// 检查 Redis 中是否已存在该用户的 JWT
	if jwtStr, err := jwtService.GetRedisJWT(key); errors.Is(err, redis.Nil) {
		// 不存在就设置新的
		if err := jwtService.SetRedisJWT(Bearer+refreshToken, key); err != nil {
			svc.Log.Error("Failed to set login status:", zap.Error(err))
			response.Fail(c, xerror.TokenGenerateFail)
			return
		}

		// 设置刷新令牌并返回
		utils.SetRefreshToken(c, Bearer+refreshToken, int(refreshClaims.ExpiresAt.Unix()-time.Now().Unix()))
		response.OkWithDetailed(c, response.Login{
			User: response.UserResp{
				CreatedAt: user.CreatedAt,
				No:        user.No,
				Email:     user.Email,
				Username:  user.Username,
				Avatar:    user.Avatar,
			},
			AccessToken:          Bearer + accessToken,
			AccessTokenExpiresAt: accessClaims.ExpiresAt.Unix() * 1000,
		}, "Successful login")
	} else if err != nil {
		// 出现错误处理
		svc.Log.Error("Failed to set login status:", zap.Error(err))
		response.Fail(c, xerror.TokenGenerateFail)

	} else {
		// Redis 中已存在该用户的 JWT，将旧的 JWT 加入黑名单，并设置新的 token
		if err := jwtService.JoinInInvalidJWT(jwtStr); err != nil {
			svc.Log.Error("Failed to invalidate jwt:", zap.Error(err))
			response.Fail(c, xerror.TokenGenerateFail)
			return
		}

		// 设置新的 JWT 到 Redis
		if err := jwtService.SetRedisJWT(Bearer+refreshToken, key); err != nil {
			svc.Log.Error("Failed to set login status:", zap.Error(err))
			response.Fail(c, xerror.TokenGenerateFail)

			return
		}

		// 设置刷新令牌并返回
		utils.SetRefreshToken(c, Bearer+refreshToken, int(refreshClaims.ExpiresAt.Unix()-time.Now().Unix()))
		response.OkWithDetailed(c, response.Login{
			User: response.UserResp{
				CreatedAt: user.CreatedAt,
				No:        user.No,
				Email:     user.Email,
				Username:  user.Username,
				Avatar:    user.Avatar,
			},
			AccessToken:          Bearer + accessToken,
			AccessTokenExpiresAt: accessClaims.ExpiresAt.Unix() * 1000,
		}, "Successful login")
	}
}

// ForgotPassword 找回密码
func (userApi *UserApi) ForgotPassword(c *gin.Context) {
	var req request.RetrievePasswordByEmail
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	// 校验验证码
	if !utils.CheckVerificationCode(c, req.VerificationCode, req.Email) {
		response.Fail(c, xerror.VerificationCodeInvalid)
		return
	}

	err = userService.ForgotPassword(req.Email, req.NewPassword)
	if err != nil {
		svc.Log.Error("Failed to retrieve the password:", zap.Error(err))
		response.Fail(c, xerror.UpdateUserFail)
		return
	}

	// 删除之前的token
	u, _ := userService.UserInfoByEmail(req.Email)
	c.Set("no", u.No)
	userService.Logout(c)

	_ = baseService.DelEmailVerificationCode(c, req.Email)

	response.OkWithMessage(c, "Successfully retrieved")

}

// Logout 登出
func (userApi *UserApi) Logout(c *gin.Context) {
	userService.Logout(c)
	response.OkWithMessage(c, "Successful logout")
}

// UserResetPassword 修改密码
func (userApi *UserApi) UserResetPassword(c *gin.Context) {
	var req request.UserResetPassword
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	no := c.GetString("no")
	err = userService.UserResetPassword(no, req.Password, req.NewPassword)
	if err != nil {
		svc.Log.Error("Failed to modify:", zap.Error(err))
		response.Fail(c, err)
		return
	}
	response.OkWithMessage(c, "Successfully changed password, please log in again")
	userService.Logout(c)
}

// UserInfo 获取个人信息
func (userApi *UserApi) UserInfo(c *gin.Context) {
	no := c.GetString("no")

	user, err := userService.UserInfoByNo(no)
	if err != nil {
		svc.Log.Error("Failed to get user information:", zap.Error(err))
		response.Fail(c, err)
		return
	}
	response.OkWithData(c, response.UserResp{
		CreatedAt: user.CreatedAt,
		No:        user.No,
		Email:     user.Email,
		Username:  user.Username,
		Avatar:    user.Avatar,
	})
}

// UserChangeInfo 修改个人信息
func (userApi *UserApi) UserChangeInfo(c *gin.Context) {
	var req request.UserChangeInfo
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}

	no := c.GetString("no")
	err = userService.UserChangeInfo(&database.User{
		BaseModel: database.BaseModel{},
		No:        no,
		Username:  req.Username,
	})
	if err != nil {
		svc.Log.Error("Failed to change user information:", zap.Error(err))
		response.Fail(c, err)
		return
	}
	response.OkWithMessage(c, "Successfully changed user information")
}

// FindUsers 管理员获取所有人信息
func (userApi *UserApi) FindUsers(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	pageInt, _ := strconv.Atoi(page)
	pageSize := c.DefaultQuery("pageSize", "10")
	pageSizeInt, _ := strconv.Atoi(pageSize)

	var req request.FindUsersReq
	c.ShouldBindJSON(&req)

	users, err := userService.FindUsers(req.No, req.Email, pageInt, pageSizeInt)
	if err != nil {
		response.Fail(c, err)
		return
	}
	total, err := userService.CountUser()
	if err != nil {
		response.Fail(c, err)
		return
	}

	var res []response.UserResp
	for _, user := range users {
		res = append(res, response.UserResp{
			No:       user.No,
			Email:    user.Email,
			Username: user.Username,
			Avatar:   user.Avatar,
		})
	}
	response.OkWithData(c, response.FindUsersResp{Users: res, Total: total})
}
