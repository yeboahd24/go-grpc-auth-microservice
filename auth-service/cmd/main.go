package main

import (
	"fmt"
	"log"
	"net"

	"github.com/auth-platform/auth-service/internal/config"
	"github.com/auth-platform/auth-service/internal/grpcclient"
	"github.com/auth-platform/auth-service/internal/handler"
	"github.com/auth-platform/auth-service/internal/model"
	"github.com/auth-platform/auth-service/proto"
	"github.com/auth-platform/auth-service/internal/ratelimiter"
	"github.com/auth-platform/auth-service/internal/redis"
	"github.com/auth-platform/auth-service/internal/repository"
	"github.com/auth-platform/auth-service/internal/service"
	"github.com/auth-platform/auth-service/internal/token"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.DBName, cfg.Database.SSLMode)
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	redisClient := redis.NewClient(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)
	userRepo := repository.NewUserRepository(db)
	jwtService := token.NewJWTService(cfg.JWT.AccessSecret, cfg.JWT.RefreshSecret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	rateLimiter := ratelimiter.NewRateLimiter(redisClient, cfg.RateLimit.MaxAttempts, cfg.RateLimit.WindowSec)

	notificationClient, err := grpcclient.NewNotificationClient(cfg.NotificationService.Host, cfg.NotificationService.Port)
	if err != nil {
		log.Fatalf("Failed to create notification client: %v", err)
	}
	defer notificationClient.Close()

	authService := service.NewAuthService(
		userRepo,
		redisClient,
		jwtService,
		rateLimiter,
		notificationClient,
	)

	// Initialize gRPC server
	authHandler := handler.NewAuthServiceServer(authService)

	lis, err := net.Listen("tcp", ":"+cfg.Server.Port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterAuthServiceServer(s, authHandler)
	reflection.Register(s)

	log.Printf("Auth service listening on port %s", cfg.Server.Port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}