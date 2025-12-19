package config

import (
	"os"
	"strconv"
	
	"github.com/joho/godotenv"
)

type Config struct {
	Server struct {
		Port string `mapstructure:"port"`
	} `mapstructure:"server"`
	
	Database struct {
		Host     string `mapstructure:"host"`
		Port     string `mapstructure:"port"`
		User     string `mapstructure:"user"`
		Password string `mapstructure:"password"`
		DBName   string `mapstructure:"dbname"`
		SSLMode  string `mapstructure:"sslmode"`
	} `mapstructure:"database"`
	
	Redis struct {
		Host     string `mapstructure:"host"`
		Port     string `mapstructure:"port"`
		Password string `mapstructure:"password"`
		DB       int    `mapstructure:"db"`
	} `mapstructure:"redis"`
	
	JWT struct {
		AccessSecret  string `mapstructure:"access_secret"`
		RefreshSecret string `mapstructure:"refresh_secret"`
		AccessTTL     int    `mapstructure:"access_ttl"`
		RefreshTTL    int    `mapstructure:"refresh_ttl"`
	} `mapstructure:"jwt"`
	
	RateLimit struct {
		MaxAttempts int `mapstructure:"max_attempts"`
		WindowSec   int `mapstructure:"window_sec"`
	} `mapstructure:"rate_limit"`
	
	NotificationService struct {
		Host string `mapstructure:"host"`
		Port string `mapstructure:"port"`
	} `mapstructure:"notification_service"`
}

func Load() (*Config, error) {
	_ = godotenv.Load() // Ignore error if .env doesn't exist
	
	config := &Config{}
	config.Server.Port = os.Getenv("SERVER_PORT")
	config.Database.Host = os.Getenv("DATABASE_HOST")
	config.Database.Port = os.Getenv("DATABASE_PORT")
	config.Database.User = os.Getenv("DATABASE_USER")
	config.Database.Password = os.Getenv("DATABASE_PASSWORD")
	config.Database.DBName = os.Getenv("DATABASE_DBNAME")
	config.Database.SSLMode = os.Getenv("DATABASE_SSLMODE")
	config.Redis.Host = os.Getenv("REDIS_HOST")
	config.Redis.Port = os.Getenv("REDIS_PORT")
	config.Redis.Password = os.Getenv("REDIS_PASSWORD")
	config.Redis.DB, _ = strconv.Atoi(os.Getenv("REDIS_DB"))
	config.JWT.AccessSecret = os.Getenv("JWT_ACCESS_SECRET")
	config.JWT.RefreshSecret = os.Getenv("JWT_REFRESH_SECRET")
	config.JWT.AccessTTL, _ = strconv.Atoi(os.Getenv("JWT_ACCESS_TTL"))
	config.JWT.RefreshTTL, _ = strconv.Atoi(os.Getenv("JWT_REFRESH_TTL"))
	config.RateLimit.MaxAttempts, _ = strconv.Atoi(os.Getenv("RATE_LIMIT_MAX_ATTEMPTS"))
	config.RateLimit.WindowSec, _ = strconv.Atoi(os.Getenv("RATE_LIMIT_WINDOW_SEC"))
	config.NotificationService.Host = os.Getenv("NOTIFICATION_SERVICE_HOST")
	config.NotificationService.Port = os.Getenv("NOTIFICATION_SERVICE_PORT")

	return config, nil
}