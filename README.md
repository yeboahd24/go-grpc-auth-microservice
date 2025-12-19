# Go gRPC Authentication Platform

A production-ready Go gRPC-based authentication platform with two independent microservices, Redis, refresh tokens, rate limiting, and Docker Compose support.

## Architecture

### Service 1: Authentication Service (Port 50051)
- User registration with email + password
- User login with email + password  
- Secure password hashing (bcrypt)
- JWT access token generation (15 minutes)
- JWT refresh token generation (7 days)
- OTP generation and storage in Redis (5 minutes TTL)
- Rate limiting for login attempts (5 attempts per 5 minutes)
- Calls Notification Service via gRPC to send OTP email

### Service 2: Notification Service (Port 50052)
- Sends OTP emails via SMTP (Mailtrap)
- Exposes gRPC API
- Handles email failures gracefully

## Tech Stack

- **Language**: Go 1.21
- **Communication**: gRPC with Protocol Buffers
- **Database**: PostgreSQL with GORM
- **Cache/Session Store**: Redis
- **Authentication**: JWT tokens with bcrypt password hashing
- **Email**: SMTP via Mailtrap
- **Configuration**: Viper for environment variables
- **Containerization**: Docker & Docker Compose

## Environment Variables

### Auth Service (.env)
```env
SERVER_PORT=50051

DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=authuser
DATABASE_PASSWORD=authpass
DATABASE_DBNAME=authdb
DATABASE_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

JWT_ACCESS_SECRET=your-super-secret-access-key-change-this-in-production
JWT_REFRESH_SECRET=your-super-secret-refresh-key-change-this-in-production
JWT_ACCESS_TTL=15
JWT_REFRESH_TTL=7

RATE_LIMIT_MAX_ATTEMPTS=5
RATE_LIMIT_WINDOW_SEC=300

NOTIFICATION_SERVICE_HOST=localhost
NOTIFICATION_SERVICE_PORT=50052
```

### Notification Service (.env)
```env
SERVER_PORT=50052

SMTP_HOST=live.smtp.mailtrap.io
SMTP_PORT=587
SMTP_USERNAME=your_mailtrap_username
SMTP_PASSWORD=your_mailtrap_password
SMTP_FROM_EMAIL=noreply@yourapp.com
```

## Setup Instructions

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)
- Mailtrap account for SMTP testing

### 1. Configure Mailtrap
1. Sign up at [Mailtrap.io](https://mailtrap.io)
2. Create a new inbox
3. Get SMTP credentials from the inbox settings
4. Update the notification service environment variables

### 2. Run with Docker Compose

```bash
# Clone/navigate to the project directory
cd /path/to/project

# Update SMTP credentials in docker/docker-compose.yml
# Edit the notification-service environment variables

# Start all services
cd docker
docker-compose up --build

# Services will be available at:
# - Auth Service: localhost:50051
# - Notification Service: localhost:50052
# - PostgreSQL: localhost:5432
# - Redis: localhost:6379
```

### 3. Local Development Setup

```bash
# Start dependencies
cd docker
docker-compose up postgres redis

# Run notification service
cd ../notification-service
go mod tidy
go run cmd/main.go

# Run auth service (in another terminal)
cd ../auth-service
go mod tidy
go run cmd/main.go
```

## API Usage

### gRPC Service Definitions

#### Auth Service (auth.proto)
```protobuf
service AuthService {
  rpc Register(RegisterRequest) returns (RegisterResponse);
  rpc Login(LoginRequest) returns (LoginResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);
}
```

#### Notification Service (notification.proto)
```protobuf
service NotificationService {
  rpc SendOTP(SendOTPRequest) returns (SendOTPResponse);
}
```

### Testing the Services

#### 1. User Registration
```bash
# Using grpcurl (install: go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest)
grpcurl -plaintext -d '{
  "email": "user@example.com",
  "password": "securepassword123"
}' localhost:50051 auth.AuthService/Register
```

#### 2. User Login
```bash
grpcurl -plaintext -d '{
  "email": "user@example.com", 
  "password": "securepassword123"
}' localhost:50051 auth.AuthService/Login
```

#### 3. Refresh Token
```bash
grpcurl -plaintext -d '{
  "refresh_token": "your_refresh_token_here"
}' localhost:50051 auth.AuthService/RefreshToken
```

## Features

### Security Features
- **Password Hashing**: bcrypt with default cost
- **JWT Tokens**: Separate access (15min) and refresh (7 days) tokens
- **Rate Limiting**: Redis-based sliding window (5 attempts per 5 minutes)
- **Input Validation**: gRPC request validation
- **Secure Headers**: gRPC metadata handling

### Operational Features
- **Health Checks**: Database and Redis connectivity checks
- **Graceful Shutdown**: Proper resource cleanup
- **Logging**: Structured logging for debugging
- **Configuration**: Environment-based configuration with Viper
- **Containerization**: Multi-stage Docker builds for optimization

### Data Flow
1. User registers → Password hashed → Stored in PostgreSQL
2. User logs in → Credentials validated → JWT tokens generated
3. OTP generated → Stored in Redis (5min TTL) → Sent via email
4. Rate limiting checked → Redis counters → Request allowed/denied
5. Token refresh → Validate refresh token → Issue new access token

## Project Structure

```
├── auth-service/
│   ├── cmd/main.go                 # Auth service entry point
│   ├── internal/
│   │   ├── config/                 # Configuration management
│   │   ├── handler/                # gRPC handlers
│   │   ├── service/                # Business logic
│   │   ├── repository/             # Data access layer
│   │   ├── model/                  # Data models
│   │   ├── redis/                  # Redis client
│   │   ├── ratelimiter/            # Rate limiting logic
│   │   ├── token/                  # JWT token management
│   │   └── grpcclient/             # gRPC client for notification service
│   ├── proto/                      # Protocol buffer definitions
│   ├── Dockerfile                  # Auth service container
│   └── .env                        # Environment variables
├── notification-service/
│   ├── cmd/main.go                 # Notification service entry point
│   ├── internal/
│   │   ├── config/                 # Configuration management
│   │   ├── handler/                # gRPC handlers
│   │   ├── service/                # Business logic
│   │   └── mailer/                 # SMTP email functionality
│   ├── proto/                      # Protocol buffer definitions
│   ├── Dockerfile                  # Notification service container
│   └── .env                        # Environment variables
└── docker/
    └── docker-compose.yml          # Full stack orchestration
```

## Production Considerations

### Security
- Change JWT secrets in production
- Use proper TLS certificates for gRPC
- Implement proper secret management (AWS Secrets Manager, etc.)
- Add request/response logging and monitoring
- Implement proper CORS and security headers

### Scalability
- Add horizontal pod autoscaling
- Implement database connection pooling
- Add Redis clustering for high availability
- Use load balancers for service distribution
- Implement circuit breakers for service resilience

### Monitoring
- Add Prometheus metrics
- Implement distributed tracing (Jaeger/Zipkin)
- Set up proper logging aggregation (ELK stack)
- Add health check endpoints
- Monitor rate limiting effectiveness

## Troubleshooting

### Common Issues

1. **Services can't connect to database**
   - Check PostgreSQL is running and accessible
   - Verify database credentials in environment variables
   - Ensure database exists and migrations ran

2. **Redis connection failed**
   - Verify Redis is running on specified host/port
   - Check Redis password if configured
   - Ensure Redis is accessible from service containers

3. **Email not sending**
   - Verify Mailtrap SMTP credentials
   - Check SMTP host and port configuration
   - Ensure firewall allows SMTP traffic

4. **Rate limiting not working**
   - Check Redis connectivity
   - Verify rate limit configuration values
   - Check if Redis keys are being created

### Logs
```bash
# View service logs
docker-compose logs auth-service
docker-compose logs notification-service
docker-compose logs postgres
docker-compose logs redis
```

## License

This project is licensed under the MIT License.