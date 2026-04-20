// Catalog Service — управление товарами, категориями, брендами, поиск в Elasticsearch.
// US 1.4 (каталог), US 2.1 (управление товарами), US 2.2 (категории).
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/musicstore/backend/internal/auth"
	"github.com/musicstore/backend/internal/catalog"
	"github.com/musicstore/backend/internal/config"
	"github.com/musicstore/backend/internal/database"
	"github.com/musicstore/backend/internal/httpserver"
	"github.com/musicstore/backend/internal/logger"
	"github.com/rs/zerolog/log"
)

const serviceName = "catalog-service"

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

	es, err := catalog.NewESSearch(cfg.ElasticsearchURL)
	if err != nil {
		log.Warn().Err(err).Msg("elasticsearch unavailable, fallback to pg search")
		es = nil
	}

	repo := catalog.NewRepository(pool)
	svc := catalog.NewService(repo, es)
	if err := svc.BootstrapIndex(ctx); err != nil {
		log.Warn().Err(err).Msg("bootstrap es index failed")
	}

	jwt := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL, serviceName)
	handlers := catalog.NewHandlers(svc, jwt)

	r := httpserver.New(serviceName)
	handlers.Register(r)

	if err := httpserver.Run(ctx, cfg.Port, r); err != nil {
		log.Error().Err(err).Msg("server error")
		os.Exit(1)
	}
}
