package mailer

import (
	"fmt"

	"gopkg.in/gomail.v2"
)

type SMTPMailer struct {
	host      string
	port      int
	username  string
	password  string
	fromEmail string
}

func NewSMTPMailer(host string, port int, username, password, fromEmail string) *SMTPMailer {
	return &SMTPMailer{
		host:      host,
		port:      port,
		username:  username,
		password:  password,
		fromEmail: fromEmail,
	}
}

func (m *SMTPMailer) SendOTP(email, otp, purpose string) error {
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.fromEmail)
	msg.SetHeader("To", email)
	msg.SetHeader("Subject", "Your OTP Code")

	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Your OTP Code</h2>
			<p>Your OTP code for %s is: <strong>%s</strong></p>
			<p>This code will expire in 5 minutes.</p>
			<p>If you didn't request this code, please ignore this email.</p>
		</body>
		</html>
	`, purpose, otp)

	msg.SetBody("text/html", body)

	dialer := gomail.NewDialer(m.host, m.port, m.username, m.password)
	
	return dialer.DialAndSend(msg)
}