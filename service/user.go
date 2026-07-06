package service

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"grs/model/database"
	"grs/svc"
	"grs/utils"
	"grs/xerror"
)

const (
	GrsUserNo = "grs:user:no:%s"
)

type UserService struct {
}

func (userService *UserService) Register(u *database.User) (*database.User, error) {
	// 从数据库中查询是否存在 No
	_, err := userModel.FindOneByNo(u.No)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, xerror.UserExisted
	}

	// 加密
	u.Password = utils.BcryptHash(u.Password)
	u.Avatar = "https://mysys.seig.edu.cn/static/img/login-background.f9f49138.jpg"
	u.RoleID = utils.ParseRole(u.No)

	if err = userModel.Create(u); err != nil {
		return nil, xerror.RegisterFail
	}

	return u, nil
}

func (userService *UserService) EmailLogin(email, password string) (*database.User, error) {
	user, err := userModel.FindOneByEmail(email)
	if err != nil {
		return nil, xerror.LoginFail
	}

	if ok := utils.BcryptCheck(password, user.Password); !ok {
		return nil, xerror.LoginFail
	}
	return user, nil
}

func (userService *UserService) ForgotPassword(email, newPwd string) error {
	user, err := userModel.FindOneByEmail(email)
	if err != nil {
		return xerror.UserAbsent
	}

	user.Password = utils.BcryptHash(newPwd)
	err = userModel.Update(user)
	if err != nil {
		return xerror.UpdateUserFail
	}
	return nil
}

func (userService *UserService) Logout(c *gin.Context) {
	no, _ := c.Get("no")
	jwtStr := utils.GetRefreshToken(c)
	utils.ClearRefreshToken(c)
	svc.Redis.Del(c, fmt.Sprintf(GrsUserNo, no))
	_ = ServiceGroupApp.JwtService.JoinInInvalidJWT(jwtStr)
}

func (userService *UserService) UserResetPassword(no, password, newPassword string) error {
	user, err := userModel.FindOneByNo(no)
	if err != nil {
		return xerror.UserAbsent
	}

	if ok := utils.BcryptCheck(password, user.Password); !ok {
		return xerror.PasswordIncorrect
	}

	user.Password = utils.BcryptHash(newPassword)
	err = userModel.Update(user)
	if err != nil {
		return xerror.UpdateUserFail
	}
	return nil
}

func (userService *UserService) UserInfoByNo(no string) (*database.User, error) {
	user, err := userModel.FindOneByNo(no)
	if err != nil {
		return nil, xerror.UserAbsent
	}
	return user, nil
}
func (userService *UserService) UserInfoByEmail(email string) (*database.User, error) {
	user, err := userModel.FindOneByEmail(email)
	if err != nil {
		return nil, xerror.UserAbsent
	}
	return user, nil
}

func (userService *UserService) UserChangeInfo(user *database.User) error {
	err := userModel.Update(user)
	if err != nil {
		return xerror.UpdateUserFail
	}
	return nil
}

func (userService *UserService) FindUsers(no, email string, page, pageSize int) ([]database.User, error) {
	offset := (page - 1) * pageSize
	users, err := userModel.FindUsers(no, email, offset, pageSize)
	if err != nil {
		return nil, xerror.FindUsersFail
	}
	return users, nil
}
func (userService *UserService) CountUser() (int64, error) {
	users, err := userModel.CountUser()
	if err != nil {
		return -1, xerror.FindUsersFail
	}
	return users, nil
}
