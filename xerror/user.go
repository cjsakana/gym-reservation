package xerror

import "grs/model/appTypes"

const (
	userExistedCode = 2000 + iota
	registerFailCode
	loginFailCode
	userAbsentCode
	updateUserFailCode
	passwordIncorrectCode
	verificationCodeInvalidCode
	findUsersFailCOde
)

var (
	UserExisted             = appTypes.New(userExistedCode, "用户已存在，请检查")
	RegisterFail            = appTypes.New(registerFailCode, "注册失败，请重试")
	LoginFail               = appTypes.New(loginFailCode, "账号或密码错误，请检查重试")
	UserAbsent              = appTypes.New(userAbsentCode, "用户不存在")
	UpdateUserFail          = appTypes.New(updateUserFailCode, "修改失败，请重试")
	PasswordIncorrect       = appTypes.New(passwordIncorrectCode, "原始密码与当前帐户不匹配")
	VerificationCodeInvalid = appTypes.New(verificationCodeInvalidCode, "验证码无效")
	FindUsersFail           = appTypes.New(findUsersFailCOde, "查找用户列表失败")
)
