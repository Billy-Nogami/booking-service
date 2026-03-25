package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	defaultHTTPAddress       = ":8080"
	defaultPostgresHost      = "postgres"
	defaultPostgresPort      = 5432
	defaultPostgresUser      = "booking_service"
	defaultPostgresPass      = "booking_service"
	defaultPostgresDB        = "booking_service"
	defaultPostgresSSL       = "disable"
	defaultMaxConns          = int32(10)
	defaultJWTSecret         = "booking-service-dev-secret"
	defaultJWTTTL            = 24 * time.Hour
	defaultConferenceBaseURL = "http://localhost:8081"
	defaultConferenceTimeout = 2 * time.Second
)

type Config struct {
	Conference ConferenceConfig
	HTTP       HTTPConfig
	JWT        JWTConfig
	Postgres   PostgresConfig
}

type HTTPConfig struct {
	Address string
}

type PostgresConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
	MaxConns int32
}

type JWTConfig struct {
	Secret string
	TTL    time.Duration
}

type ConferenceConfig struct {
	BaseURL string
	Timeout time.Duration
}

func Load() Config {
	return Config{
		Conference: ConferenceConfig{
			BaseURL: getEnv("CONFERENCE_BASE_URL", defaultConferenceBaseURL),
			Timeout: getEnvAsDuration("CONFERENCE_TIMEOUT", defaultConferenceTimeout),
		},
		HTTP: HTTPConfig{
			Address: getEnv("APP_ADDRESS", defaultHTTPAddress),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", defaultJWTSecret),
			TTL:    getEnvAsDuration("JWT_TTL", defaultJWTTTL),
		},
		Postgres: PostgresConfig{
			Host:     getEnv("POSTGRES_HOST", defaultPostgresHost),
			Port:     getEnvAsInt("POSTGRES_PORT", defaultPostgresPort),
			User:     getEnv("POSTGRES_USER", defaultPostgresUser),
			Password: getEnv("POSTGRES_PASSWORD", defaultPostgresPass),
			Database: getEnv("POSTGRES_DB", defaultPostgresDB),
			SSLMode:  getEnv("POSTGRES_SSL_MODE", defaultPostgresSSL),
			MaxConns: int32(getEnvAsInt("POSTGRES_MAX_CONNS", int(defaultMaxConns))),
		},
	}
}

func (c PostgresConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
		c.SSLMode,
	)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvAsInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}
