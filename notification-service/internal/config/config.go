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
	
	SMTP struct {
		Host      string `mapstructure:"host"`
		Port      int    `mapstructure:"port"`
		Username  string `mapstructure:"username"`
		Password  string `mapstructure:"password"`
		FromEmail string `mapstructure:"from_email"`
	} `mapstructure:"smtp"`
}

func Load() (*Config, error) {
	_ = godotenv.Load() // Ignore error if .env doesn't exist
	
	config := &Config{}
	config.Server.Port = os.Getenv("SERVER_PORT")
	config.SMTP.Host = os.Getenv("SMTP_HOST")
	config.SMTP.Port, _ = strconv.Atoi(os.Getenv("SMTP_PORT"))
	config.SMTP.Username = os.Getenv("SMTP_USERNAME")
	config.SMTP.Password = os.Getenv("SMTP_PASSWORD")
	config.SMTP.FromEmail = os.Getenv("SMTP_FROM_EMAIL")

	return config, nil
}