package service

import (
	"context"
	"fmt"
	"time"

	"github.com/auth-platform/auth-service/internal/grpcclient"
	"github.com/auth-platform/auth-service/internal/model"
	"github.com/auth-platform/auth-service/internal/ratelimiter"
	"github.com/auth-platform/auth-service/internal/redis"
	"github.com/auth-platform/auth-service/internal/repository"
	"github.com/auth-platform/auth-service/internal/token"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo         *repository.UserRepository
	redis            *redis.Client
	jwtService       *token.JWTService
	rateLimiter      *ratelimiter.RateLimiter
	notificationClient *grpcclient.NotificationClient
}

func NewAuthService(
	userRepo *repository.UserRepository,
	redis *redis.Client,
	jwtService *token.JWTService,
	rateLimiter *ratelimiter.RateLimiter,
	notificationClient *grpcclient.NotificationClient,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		redis:            redis,
		jwtService:       jwtService,
		rateLimiter:      rateLimiter,
		notificationClient: notificationClient,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (uint, error) {
	// Check if user already exists
	_, err := s.userRepo.GetByEmail(email)
	if err == nil {
		return 0, fmt.Errorf("user already exists")
	}
	if err != gorm.ErrRecordNotFound {
		return 0, err
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	// Create user
	user := &model.User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := s.userRepo.Create(user); err != nil {
		return 0, err
	}

	return user.ID, nil
}

func (s *AuthService) Login(ctx context.Context, email, password, clientIP string) (string, string, int64, error) {
	// Rate limiting
	identifier := fmt.Sprintf("%s:%s", clientIP, email)
	allowed, err := s.rateLimiter.Allow(ctx, identifier)
	if err != nil {
		return "", "", 0, err
	}
	if !allowed {
		return "", "", 0, fmt.Errorf("rate limit exceeded")
	}

	// Get user
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return "", "", 0, fmt.Errorf("invalid credentials")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", 0, fmt.Errorf("invalid credentials")
	}

	// Generate tokens
	accessToken, expiresAt, err := s.jwtService.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return "", "", 0, err
	}

	refreshToken, err := s.jwtService.GenerateRefreshToken(user.ID, user.Email)
	if err != nil {
		return "", "", 0, err
	}

	// Generate and store OTP
	otp, err := token.GenerateOTP()
	if err != nil {
		return "", "", 0, err
	}

	otpKey := fmt.Sprintf("otp:%s", email)
	if err := s.redis.Set(ctx, otpKey, otp, 5*time.Minute); err != nil {
		return "", "", 0, err
	}

	// Send OTP via notification service
	if err := s.notificationClient.SendOTP(ctx, email, otp, "login_verification"); err != nil {
		// Log error but don't fail the login
		fmt.Printf("Failed to send OTP: %v\n", err)
	}

	return accessToken, refreshToken, expiresAt, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, int64, error) {
	// Validate refresh token
	claims, err := s.jwtService.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", 0, fmt.Errorf("invalid refresh token")
	}

	// Generate new access token
	accessToken, expiresAt, err := s.jwtService.GenerateAccessToken(claims.UserID, claims.Email)
	if err != nil {
		return "", 0, err
	}

	return accessToken, expiresAt, nil
}