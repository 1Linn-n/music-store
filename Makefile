.PHONY: help up down restart logs ps clean
.PHONY: build build-backend build-admin
.PHONY: migrate migrate-create seed
.PHONY: test test-backend test-mobile test-admin
.PHONY: lint lint-backend lint-admin lint-mobile fmt
.PHONY: docs

COMPOSE := docker compose
GO := go

help:
	@echo "MusicStore — доступные команды:"
	@echo ""
	@echo "  Инфраструктура:"
	@echo "    make up           — поднять весь стек"
	@echo "    make down         — остановить всё"
	@echo "    make restart      — рестарт"
	@echo "    make logs         — хвост логов"
	@echo "    make ps           — статус контейнеров"
	@echo "    make clean        — down + удалить volumes"
	@echo ""
	@echo "  Сборка:"
	@echo "    make build        — собрать все образы"
	@echo "    make build-backend— только backend"
	@echo "    make build-admin  — только admin-web"
	@echo ""
	@echo "  БД:"
	@echo "    make migrate      — применить миграции"
	@echo "    make seed         — наполнить тестовыми данными"
	@echo ""
	@echo "  Проверки:"
	@echo "    make test         — все тесты"
	@echo "    make lint         — все линтеры"
	@echo "    make fmt          — форматирование"
	@echo ""
	@echo "  Документация:"
	@echo "    make docs         — собрать Dokka/godoc/TypeDoc"

# ---------------- Инфраструктура ----------------

up:
	@[ -f .env ] || cp .env.example .env
	$(COMPOSE) up -d --build
	@echo ""
	@echo "Готово. Сервисы:"
	@echo "  API Gateway:  http://localhost:8080"
	@echo "  Admin Web:    http://localhost:3000"
	@echo "  MinIO:        http://localhost:9001"
	@echo "  RabbitMQ:     http://localhost:15672"
	@echo "  Grafana:      http://localhost:3001"
	@echo "  Prometheus:   http://localhost:9090"

down:
	$(COMPOSE) down

restart: down up

logs:
	$(COMPOSE) logs -f --tail=100

ps:
	$(COMPOSE) ps

clean:
	$(COMPOSE) down -v

# ---------------- Сборка ----------------

build: build-backend build-admin

build-backend:
	$(COMPOSE) build auth-service catalog-service

build-admin:
	$(COMPOSE) build admin-web

# ---------------- БД ----------------

migrate:
	cd backend && $(GO) run ./cmd/migrate up

seed:
	cd backend && $(GO) run ./cmd/seed

# ---------------- Тесты ----------------

test: test-backend test-admin

test-backend:
	cd backend && $(GO) test ./... -cover

test-mobile:
	cd mobile-app && ./gradlew test

test-admin:
	cd admin-web && npm test

# ---------------- Линт / формат ----------------

lint: lint-backend lint-admin lint-mobile

lint-backend:
	cd backend && golangci-lint run

lint-admin:
	cd admin-web && npm run lint

lint-mobile:
	cd mobile-app && ./gradlew ktlintCheck

fmt:
	cd backend && gofmt -s -w .
	cd admin-web && npm run format
	cd mobile-app && ./gradlew ktlintFormat

# ---------------- Документация ----------------

docs:
	cd mobile-app && ./gradlew dokkaHtml
	cd backend && swag init -g cmd/auth-service/main.go -o api/docs
	cd admin-web && npm run docs
	cd docs && mkdocs build
