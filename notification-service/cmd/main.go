package main

import (
	"log"
	"net"

	"github.com/auth-platform/notification-service/internal/config"
	"github.com/auth-platform/notification-service/internal/handler"
	"github.com/auth-platform/notification-service/internal/mailer"
	"github.com/auth-platform/notification-service/proto"
	"github.com/auth-platform/notification-service/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize mailer
	smtpMailer := mailer.NewSMTPMailer(
		cfg.SMTP.Host,
		cfg.SMTP.Port,
		cfg.SMTP.Username,
		cfg.SMTP.Password,
		cfg.SMTP.FromEmail,
	)

	// Initialize services
	notificationService := service.NewNotificationService(smtpMailer)

	// Initialize gRPC server
	notificationHandler := handler.NewNotificationServiceServer(notificationService)

	lis, err := net.Listen("tcp", ":"+cfg.Server.Port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterNotificationServiceServer(s, notificationHandler)
	reflection.Register(s)

	log.Printf("Notification service listening on port %s", cfg.Server.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}