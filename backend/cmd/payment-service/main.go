// Payment Service — интеграция с YooKassa и управление платежами (US 1.9).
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
	"github.com/musicstore/backend/internal/notifier"
	"github.com/musicstore/backend/internal/order"
	"github.com/musicstore/backend/internal/payment"
	"github.com/rs/zerolog/log"
)

const serviceName = "payment-service"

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

	repo := payment.NewRepository(pool)
	ordersRepo := order.NewRepository(pool)
	ordersSvc := order.NewService(ordersRepo, notifier.New(cfg.FCMMockURL))

	ykBaseURL := os.Getenv("YOOKASSA_BASE_URL")
	if ykBaseURL == "" {
		ykBaseURL = "http://yookassa-mock:8090"
	}
	yk := payment.NewYooKassaClient(
		ykBaseURL,
		os.Getenv("YOOKASSA_SHOP_ID"),
		os.Getenv("YOOKASSA_SECRET_KEY"),
	)

	svc := payment.NewService(repo, yk, ordersSvc)
	jwt := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL, serviceName)
	handlers := payment.NewHandlers(svc, jwt)

	r := httpserver.New(serviceName)
	handlers.Register(r)

	if err := httpserver.Run(ctx, cfg.Port, r); err != nil {
		log.Error().Err(err).Msg("server error")
		os.Exit(1)
	}
}
