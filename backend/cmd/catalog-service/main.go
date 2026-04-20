// Catalog Service — управление товарами, категориями, брендами, поиск в Elasticsearch.
//
// На этапе 0 реализован только health endpoint. CRUD и поиск — этап 1 (US 1.3, 1.4).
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

const serviceName = "catalog-service"

func main() {
	cfg, err := config.Load(serviceName)
	if err != nil {
		panic(err)
	}
	logger.Init(serviceName, cfg.LogLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	r := httpserver.New(serviceName)

	if err := httpserver.Run(ctx, cfg.Port, r); err != nil {
		log.Error().Err(err).Msg("server error")
		os.Exit(1)
	}
}
