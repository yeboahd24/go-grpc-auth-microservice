package handler

import (
	"context"

	"github.com/auth-platform/notification-service/internal/service"
	"github.com/auth-platform/notification-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// NotificationServiceServer represents the notification service server
type NotificationServiceServer struct {
	notificationService *service.NotificationService
	proto.UnimplementedNotificationServiceServer
}

// NewNotificationServiceServer creates a new notification service server
func NewNotificationServiceServer(notificationService *service.NotificationService) *NotificationServiceServer {
	return &NotificationServiceServer{
		notificationService: notificationService,
	}
}

// SendOTP handles sending OTP emails
func (s *NotificationServiceServer) SendOTP(ctx context.Context, req *proto.SendOTPRequest) (*proto.SendOTPResponse, error) {
	if req.Email == "" || req.Otp == "" {
		return nil, status.Error(codes.InvalidArgument, "email and otp are required")
	}

	if err := s.notificationService.SendOTP(ctx, req.Email, req.Otp, req.Purpose); err != nil {
		return &proto.SendOTPResponse{
			Success: false,
			Message: "Failed to send OTP",
		}, nil
	}

	return &proto.SendOTPResponse{
		Success: true,
		Message: "OTP sent successfully",
	}, nil
}

