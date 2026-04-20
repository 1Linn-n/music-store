# MusicStore

Мобильное приложение интернет-магазина музыкальных инструментов.

Учебный проект по дисциплине «Системная и программная инженерия», МИРЭА, ИКБО-22-23.
Авторы: **Стяжкин Р.О., Ярыгин М.Р.**

## Архитектура

Моно-репозиторий с четырьмя независимыми модулями:

| Модуль | Стек | Назначение |
|---|---|---|
| `mobile-app/` | Kotlin + Jetpack Compose + KMM + SwiftUI | Клиент для Android и iOS, Warehouse App |
| `backend/` | Go 1.22 + Gin | Микросервисы (auth, catalog, cart, order, payment, review, notification, analytics) |
| `admin-web/` | React 18 + TypeScript + Vite | Веб-панель администратора |
| `infrastructure/` | Docker Compose, Kubernetes, NGINX, Prometheus | Оркестрация и наблюдаемость |
| `mocks/` | Go | Эмуляторы внешних сервисов (ЮKassa, FCM) |
| `docs/` | MkDocs Material | Техническая документация |

Полная архитектура — см. `Практическая_работа_5_8_Стяжкин_РО_Ярыгин_МР.pdf` (ПР 7).

## Инфраструктура (docker-compose)

- **PostgreSQL 16** — основная БД
- **Redis 7** — кэш и refresh-токены
- **Elasticsearch 8** — полнотекстовый поиск товаров
- **RabbitMQ 3** — асинхронная обработка событий (`order.created`, `order.status_changed` и др.)
- **MinIO** — S3-совместимое хранилище для изображений
- **NGINX** — API Gateway + reverse proxy
- **Prometheus + Grafana** — метрики и дашборды

## Быстрый старт

Требуется: Docker Desktop, Go 1.22+, Node.js 20+, JDK 17, Make.

```bash
# поднять весь стек
make up

# применить миграции и наполнить тестовыми данными
make migrate
make seed

# логи
make logs

# остановить
make down
```

После `make up` будут доступны:

| Сервис | URL |
|---|---|
| API Gateway (NGINX) | http://localhost:8080 |
| Admin Web | http://localhost:3000 |
| MinIO Console | http://localhost:9001 (minioadmin / minioadmin) |
| RabbitMQ UI | http://localhost:15672 (guest / guest) |
| Grafana | http://localhost:3001 (admin / admin) |
| Prometheus | http://localhost:9090 |
| Elasticsearch | http://localhost:9200 |

## Разработка

- Ветвление — **Git Flow**: `main`, `develop`, `feature/<TASK-ID>-<slug>`.
- Коммиты — **Conventional Commits**: `feat(catalog): add fulltext search`.
- Подробнее — `CONTRIBUTING.md`.

## Документация

- **Разработчикам:** Dokka (Kotlin), godoc + Swagger (Go), TypeDoc (admin-web) — сборка через `make docs`.
- **Пользователям:** GitHub Wiki, исходники в `docs/user/`.
- **Architectural Decision Records:** `docs/adr/`.

## Статус

Проект в разработке. См. `tmp/plans/PLAN.md` для поэтапного плана.
