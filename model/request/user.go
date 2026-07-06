package request

type RegisterUserByEmailReq struct {
	No               string `json:"no"`       // 学号/工号
	Username         string `json:"username"` // 用户名
	Password         string `json:"password"` // 密码
	Email            string `json:"email"`    // 邮箱
	VerificationCode string `json:"verification_code"`
}

type RegisterUserByWxReq struct {
	No               string `json:"no"`       // 学号/工号
	Username         string `json:"username"` // 用户名
	Password         string `json:"password"` // 密码
	Openid           string `json:"openid"`   // openid
	VerificationCode string `json:"verification_code" binding:"required,len=6"`
}

type LoginByEmailReq struct {
	Password string `json:"password"` // 密码
	Email    string `json:"email"`    // 邮箱
}

//type LoginByWxReq struct {
//
//}

type RetrievePasswordByEmail struct {
	Email            string `json:"email" binding:"required"`
	VerificationCode string `json:"verification_code" binding:"required"`
	NewPassword      string `json:"new_password" binding:"required"`
}

type UserResetPassword struct {
	Password    string `json:"password" binding:"required"` // 原密码
	NewPassword string `json:"new_password" binding:"required"`
}

type UserChangeInfo struct {
	Username string `json:"username" binding:"required,max=20"`
}

type FindUsersReq struct {
	No    string `json:"no"`
	Email string `json:"email"`
}
