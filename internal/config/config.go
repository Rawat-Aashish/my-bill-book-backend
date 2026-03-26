package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
}

type AppConfig struct {
	Name                   string
	Environment            string
	Port                   string
	ReadTimeoutSeconds     int
	WriteTimeoutSeconds    int
	ShutdownTimeoutSeconds int
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
	Timezone string
}

type JWTConfig struct {
	Secret      string
	Issuer      string
	ExpiryHours int
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		App: AppConfig{
			Name:                   os.Getenv("APP_NAME"),
			Environment:            os.Getenv("APP_ENV"),
			Port:                   os.Getenv("APP_PORT"),
			ReadTimeoutSeconds:     parseIntEnv("APP_READ_TIMEOUT_SECONDS"),
			WriteTimeoutSeconds:    parseIntEnv("APP_WRITE_TIMEOUT_SECONDS"),
			ShutdownTimeoutSeconds: parseIntEnv("APP_SHUTDOWN_TIMEOUT_SECONDS"),
		},
		Database: DatabaseConfig{
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			Name:     os.Getenv("DB_NAME"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			SSLMode:  os.Getenv("DB_SSL_MODE"),
			Timezone: os.Getenv("DB_TIMEZONE"),
		},
		JWT: JWTConfig{
			Secret:      os.Getenv("JWT_SECRET"),
			Issuer:      os.Getenv("JWT_ISSUER"),
			ExpiryHours: parseIntEnv("JWT_EXPIRY_HOURS"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	requiredValues := map[string]string{
		"APP_NAME":    c.App.Name,
		"APP_ENV":     c.App.Environment,
		"APP_PORT":    c.App.Port,
		"DB_HOST":     c.Database.Host,
		"DB_PORT":     c.Database.Port,
		"DB_NAME":     c.Database.Name,
		"DB_USER":     c.Database.User,
		"DB_PASSWORD": c.Database.Password,
		"DB_SSL_MODE": c.Database.SSLMode,
		"DB_TIMEZONE": c.Database.Timezone,
		"JWT_SECRET":  c.JWT.Secret,
		"JWT_ISSUER":  c.JWT.Issuer,
	}

	for key, value := range requiredValues {
		if value == "" {
			return fmt.Errorf("%s is required", key)
		}
	}

	if c.App.ReadTimeoutSeconds <= 0 {
		return errors.New("APP_READ_TIMEOUT_SECONDS must be greater than 0")
	}
	if c.App.WriteTimeoutSeconds <= 0 {
		return errors.New("APP_WRITE_TIMEOUT_SECONDS must be greater than 0")
	}
	if c.App.ShutdownTimeoutSeconds <= 0 {
		return errors.New("APP_SHUTDOWN_TIMEOUT_SECONDS must be greater than 0")
	}
	if c.JWT.ExpiryHours <= 0 {
		return errors.New("JWT_EXPIRY_HOURS must be greater than 0")
	}

	return nil
}

func parseIntEnv(key string) int {
	value := os.Getenv(key)
	if value == "" {
		return 0
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return number
}
