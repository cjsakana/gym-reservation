package service

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"grs/svc"
	"grs/utils"
	"time"
)

type BaseService struct {
}

const (
	GrsEmailVerificationCode = "grs:email:code:%s"
)

func (baseService *BaseService) SendEmailVerificationCode(c *gin.Context, to string) error {
	verificationCode := utils.GenerateVerificationCode(6)

	svc.Redis.Set(c, fmt.Sprintf(GrsEmailVerificationCode, to), verificationCode, 5*time.Minute).Err()

	subject := "您的邮箱验证码"
	body := `亲爱的同学/老师：[` + to + `]，<br/>
<br/>
感谢您使用广软运动场预约系统！为了确保您的邮箱安全，请使用以下验证码进行验证：<br/>
<br/>
验证码：[<font color="blue"><u>` + verificationCode + `</u></font>]<br/>
该验证码在 5 分钟内有效，请尽快使用。<br/>
<br/>
如果您没有请求此验证码，请忽略此邮件。
<br/>
如有任何疑问，请联系我们的支持团队：<br/>
邮箱：` + svc.Config.Email.From + `<br/>
<br/>
祝好，<br/>` +
		svc.Config.Website.Title + `<br/>
<br/>`

	_ = utils.Email(to, subject, body)

	return nil
}

func (baseService *BaseService) DelEmailVerificationCode(c *gin.Context, email string) error {
	_ = svc.Redis.Del(c, fmt.Sprintf(GrsEmailVerificationCode, email)).Err()
	return nil
}

func (baseService *BaseService) SendEmailCancelRez(RezName, reason, to string) error {
	subject := "取消预约"
	body := `亲爱的同学/老师：[` + to + `]，<br/>
<br/>
感谢您使用广软运动场预约系统！你之前预约的<b> ` + RezName + `</b>已取消预约，原因是<b>` + reason + `</b>。
<br/>

如有任何疑问，请联系我们的支持团队：<br/>
邮箱：` + svc.Config.Email.From + `<br/>
<br/>
祝好，<br/>` +
		svc.Config.Website.Title + `<br/>
<br/>`

	_ = utils.Email(to, subject, body)

	return nil
}
