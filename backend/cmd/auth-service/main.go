// Auth Service — регистрация, авторизация, выпуск JWT, refresh-токены.
//
// На этапе 0 реализован только health endpoint. Логика регистрации/входа
// добавляется в этапе 1 (US 1.1, 1.2).
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/musicstore/backend/internal/config"
	"github.com/musicstore/backend/internal/httpserver"
	"github.com/musicstore/backend/internal/logger"
	"github.com/rs/zerolog/log"
)

const serviceName = "auth-service"

func main() {
	cfg, err := config.Load(serviceName)
	if err != nil {
		panic(err)
	}
	logger.Init(serviceName, cfg.LogLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	r := httpserver.New(serviceName)

	// Роуты появятся на этапе 1: /api/v1/auth/register, /login, /refresh, /google/callback.

	if err := httpserver.Run(ctx, cfg.Port, r); err != nil {
		log.Error().Err(err).Msg("server error")
		os.Exit(1)
	}
}
