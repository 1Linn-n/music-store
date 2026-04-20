// Notification Service — хранит и выдаёт уведомления пользователям (US 3.5).
// Источник уведомлений — fcm-mock через /internal/notifications.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/musicstore/backend/internal/auth"
	"github.com/musicstore/backend/internal/config"
	"github.com/musicstore/backend/internal/database"
	"github.com/musicstore/backend/internal/httpserver"
	"github.com/musicstore/backend/internal/logger"
	"github.com/musicstore/backend/internal/notification"
	"github.com/rs/zerolog/log"
)

const serviceName = "notification-service"

func main() {
	cfg, err := config.Load(serviceName)
	if err != nil {
		panic(err)
	}
	logger.Init(serviceName, cfg.LogLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("connect db")
	}
	defer pool.Close()

	repo := notification.NewRepository(pool)
	jwt := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL, serviceName)
	handlers := notification.NewHandlers(repo, jwt)

	r := httpserver.New(serviceName)
	handlers.Register(r)

	if err := httpserver.Run(ctx, cfg.Port, r); err != nil {
		log.Error().Err(err).Msg("server error")
		os.Exit(1)
	}
}
