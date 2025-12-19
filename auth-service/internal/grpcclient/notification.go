package grpcclient

import (
	"context"
	"fmt"

	notificationpb "github.com/auth-platform/auth-service/proto/notification"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// NotificationClient represents the notification service client
type NotificationClient struct {
	conn   *grpc.ClientConn
	client notificationpb.NotificationServiceClient
}

// NewNotificationClient creates a new notification service client
func NewNotificationClient(host, port string) (*NotificationClient, error) {
	conn, err := grpc.Dial(
		fmt.Sprintf("%s:%s", host, port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &NotificationClient{
		conn:   conn,
		client: notificationpb.NewNotificationServiceClient(conn),
	}, nil
}

// SendOTP sends OTP via notification service
func (nc *NotificationClient) SendOTP(ctx context.Context, email, otp, purpose string) error {
	_, err := nc.client.SendOTP(ctx, &notificationpb.SendOTPRequest{
		Email:   email,
		Otp:     otp,
		Purpose: purpose,
	})
	return err
}

// Close closes the gRPC connection
func (nc *NotificationClient) Close() error {
	return nc.conn.Close()
}