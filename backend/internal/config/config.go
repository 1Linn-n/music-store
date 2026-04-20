// Package config загружает настройки сервиса из переменных окружения.
//
// Все Go-сервисы в проекте используют одинаковый набор базовых переменных
// (PORT, LOG_LEVEL, DATABASE_URL и т.д.) и читают их через Load().
// Специфичные для сервиса переменные добавляются через отдельные функции
// (например, ElasticsearchURL()).
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config — общие настройки любого Go-сервиса в backend/.
type Config struct {
	ServiceName string
	Port        int
	LogLevel    string

	DatabaseURL      string
	RedisURL         string
	ElasticsearchURL string
	RabbitMQURL      string

	MinioEndpoint      string
	MinioAccessKey     string
	MinioSecretKey     string
	MinioUseSSL        bool
	MinioPublicURL     string
	ReviewPhotoBucket  string
	ProductPhotoBucket string

	FCMMockURL string

	JWTSecret          string
	JWTAccessTTL       time.Duration
	JWTRefreshTTL      time.Duration

	GoogleOAuthClientID     string
	GoogleOAuthClientSecret string
	GoogleOAuthRedirectURL  string
}

// Load читает конфиг из env. service передаётся точкой входа
// (например, "auth-service") и используется в логах.
func Load(service string) (*Config, error) {
	port, err := strconv.Atoi(getEnv("PORT", "8000"))
	if err != nil {
		return nil, fmt.Errorf("invalid PORT: %w", err)
	}
	return &Config{
		ServiceName:      service,
		Port:             port,
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		RedisURL:         getEnv("REDIS_URL", ""),
		ElasticsearchURL: getEnv("ELASTICSEARCH_URL", ""),
		RabbitMQURL:      getEnv("RABBITMQ_URL", ""),
		MinioEndpoint:    getEnv("MINIO_ENDPOINT", ""),
		MinioAccessKey:   getEnv("MINIO_ACCESS_KEY", ""),
		MinioSecretKey:   getEnv("MINIO_SECRET_KEY", ""),
		MinioUseSSL:        getEnv("MINIO_USE_SSL", "false") == "true",
		MinioPublicURL:     getEnv("MINIO_PUBLIC_URL", ""),
		ReviewPhotoBucket:  getEnv("REVIEW_PHOTO_BUCKET", "review-photos"),
		ProductPhotoBucket: getEnv("PRODUCT_PHOTO_BUCKET", "product-photos"),
		FCMMockURL:         getEnv("FCM_MOCK_URL", ""),
		JWTSecret:        getEnv("JWT_SECRET", "dev-secret-change-me"),
		JWTAccessTTL:     getDuration("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL:    getDuration("JWT_REFRESH_TTL", 30*24*time.Hour),
		GoogleOAuthClientID:     getEnv("GOOGLE_OAUTH_CLIENT_ID", ""),
		GoogleOAuthClientSecret: getEnv("GOOGLE_OAUTH_CLIENT_SECRET", ""),
		GoogleOAuthRedirectURL:  getEnv("GOOGLE_OAUTH_REDIRECT_URL", ""),
	}, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}
