package service

import (
	"context"

	"github.com/auth-platform/notification-service/internal/mailer"
)

type NotificationService struct {
	mailer *mailer.SMTPMailer
}

func NewNotificationService(mailer *mailer.SMTPMailer) *NotificationService {
	return &NotificationService{
		mailer: mailer,
	}
}

func (s *NotificationService) SendOTP(ctx context.Context, email, otp, purpose string) error {
	return s.mailer.SendOTP(email, otp, purpose)
}