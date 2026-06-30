package service

import (
	"fmt"

	"gofood-takeout/internal/config"

	gomail "gopkg.in/gomail.v2"
)

type MailService struct{}

func NewMailService() *MailService {
	return &MailService{}
}

func (s *MailService) SendLoginCode(toEmail, code string) error {
	if config.C.Mail.Host == "" || config.C.Mail.Username == "" || config.C.Mail.Password == "" {
		return fmt.Errorf("邮箱服务未配置完整")
	}

	message := gomail.NewMessage()
	message.SetHeader("From", message.FormatAddress(config.C.Mail.Username, config.C.Mail.FromName))
	message.SetHeader("To", toEmail)
	message.SetHeader("Subject", "GoFood 外卖登录验证码")
	message.SetBody("text/html", fmt.Sprintf(`
<div style="font-family:Arial,sans-serif;line-height:1.6">
  <h2>GoFood 外卖登录验证码</h2>
  <p>你的验证码是：</p>
  <div style="font-size:28px;font-weight:bold;letter-spacing:6px;color:#ff9900">%s</div>
  <p>验证码 %d 分钟内有效，请勿泄露给他人。</p>
</div>`, code, config.C.Mail.CodeTTL/60))

	dialer := gomail.NewDialer(config.C.Mail.Host, config.C.Mail.Port, config.C.Mail.Username, config.C.Mail.Password)
	dialer.SSL = true
	return dialer.DialAndSend(message)
}
