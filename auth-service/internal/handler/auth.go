package handler

import (
	"context"
	"strconv"

	"github.com/auth-platform/auth-service/internal/service"
	"github.com/auth-platform/auth-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AuthServiceServer represents the auth service server
type AuthServiceServer struct {
	authService *service.AuthService
	proto.UnimplementedAuthServiceServer
}

// UnimplementedAuthServiceServer placeholder for proto generation
type UnimplementedAuthServiceServer struct{}



// NewAuthServiceServer creates a new auth service server
func NewAuthServiceServer(authService *service.AuthService) *AuthServiceServer {
	return &AuthServiceServer{
		authService: authService,
	}
}

// Register handles user registration
func (s *AuthServiceServer) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}

	userID, err := s.authService.Register(ctx, req.Email, req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &proto.RegisterResponse{
		Success: true,
		Message: "User registered successfully",
		UserId:  strconv.FormatUint(uint64(userID), 10),
	}, nil
}

// Login handles user login
func (s *AuthServiceServer) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}

	// Get client IP from metadata
	clientIP := "unknown"
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if ips := md.Get("x-forwarded-for"); len(ips) > 0 {
			clientIP = ips[0]
		}
	}

	accessToken, refreshToken, expiresAt, err := s.authService.Login(ctx, req.Email, req.Password, clientIP)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return &proto.LoginResponse{
		AccessToken:          accessToken,
		RefreshToken:         refreshToken,
		AccessTokenExpiresAt: expiresAt,
	}, nil
}

// RefreshToken handles token refresh
func (s *AuthServiceServer) RefreshToken(ctx context.Context, req *proto.RefreshTokenRequest) (*proto.RefreshTokenResponse, error) {
	if req.RefreshToken == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	accessToken, expiresAt, err := s.authService.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return &proto.RefreshTokenResponse{
		AccessToken:          accessToken,
		AccessTokenExpiresAt: expiresAt,
	}, nil
}