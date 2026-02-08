package utils

import (
	"crypto/tls"
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

type EmailService struct {
	dialer *gomail.Dialer
	from   string
}

func NewEmailService() *EmailService {
	host := os.Getenv("SMTP_HOST")
	port := 587
	username := os.Getenv("SMTP_USERNAME")
	password := os.Getenv("SMTP_PASSWORD")
	from := os.Getenv("SMTP_FROM")

	d := gomail.NewDialer(host, port, username, password)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: false}

	return &EmailService{
		dialer: d,
		from:   from,
	}
}

func (e *EmailService) SendVerificationEmail(to, token string) error {
	baseURL := os.Getenv("BASE_URL")
	verifyURL := fmt.Sprintf("%s/verify-email?token=%s", baseURL, token)

	m := gomail.NewMessage()
	m.SetHeader("From", e.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Verify your email address")
	m.SetBody("text/html", fmt.Sprintf(`
		<h2>Welcome to WebhookLab!</h2>
		<p>Please verify your email address by clicking the link below:</p>
		<p><a href="%s">Verify Email</a></p>
		<p>Or copy this link: %s</p>
		<p>This link will expire in 24 hours.</p>
	`, verifyURL, verifyURL))

	return e.dialer.DialAndSend(m)
}

func (e *EmailService) SendPasswordResetEmail(to, token string) error {
	baseURL := os.Getenv("BASE_URL")
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", baseURL, token)

	m := gomail.NewMessage()
	m.SetHeader("From", e.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Reset your password")
	m.SetBody("text/html", fmt.Sprintf(`
		<h2>Password Reset Request</h2>
		<p>You requested to reset your password. Click the link below to reset it:</p>
		<p><a href="%s">Reset Password</a></p>
		<p>Or copy this link: %s</p>
		<p>This link will expire in 1 hour.</p>
		<p>If you didn't request this, please ignore this email.</p>
	`, resetURL, resetURL))

	return e.dialer.DialAndSend(m)
}
