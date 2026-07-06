package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"grs/model/request"
	"grs/model/response"
	"grs/xerror"
)

type BaseApi struct {
}

// SendEmailVerificationCode 发送邮箱验证码
func (baseApi *BaseApi) SendEmailVerificationCode(c *gin.Context) {
	var req request.SendEmailVerificationCode
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.Fail(c, xerror.FailBindJSON)
		return
	}
	fmt.Println("req", req.Email)
	_ = baseService.SendEmailVerificationCode(c, req.Email)
	response.OkWithMessage(c, "SendVerificationCode success")
}
