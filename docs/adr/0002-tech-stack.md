# ADR-0002: Технологический стек

**Дата:** 2026-04-20
**Статус:** Принято (унаследовано из защищённой ПР 7)
**Контекст:** Этап 0

## Решение

Стек зафиксирован в защищённой ПР 7 и не пересматривается:

| Слой | Технология |
|---|---|
| Mobile | Kotlin 2.0 + Jetpack Compose + **KMM** (Android 8.0+, iOS 12.0+) |
| Mobile shared | Ktor 2.3, kotlinx.serialization, Koin 3.5 |
| iOS UI | SwiftUI (минимальная реализация) |
| Backend | Go 1.22 + Gin 1.10, микросервисная архитектура |
| Database | PostgreSQL 16 + pg_trgm + citext |
| Cache | Redis 7 |
| Search | Elasticsearch 8 |
| Queue | RabbitMQ 3.13 |
| Object storage | MinIO (S3-совместимый) |
| API Gateway | NGINX 1.25 |
| Admin Web | React 18 + TypeScript + Vite, TanStack Query |
| Infrastructure | Docker Compose (local), Kubernetes (prod-артефакт) |
| Observability | Prometheus 2.51 + Grafana 10 |
| Push | FCM / APNS (моки в этапах 0-3) |
| Payment | ЮKassa / Stripe (mock-эмулятор) |
| Auth | bcrypt + JWT (access+refresh), Google OAuth 2.0 |

## Упрощения относительно прод-настроек

Все компоненты запускаются **локально** через Docker Compose в **минимально-рабочей конфигурации**:

- Elasticsearch: single-node, `xpack.security.enabled=false`, heap 256-512 MB.
- RabbitMQ: стандартный default vhost, guest/guest.
- PostgreSQL: single instance, без репликации.
- MinIO: один контейнер, один bucket `products`.
- Kubernetes: только манифесты в `infrastructure/k8s/`, без реального деплоя.
- ЮKassa, FCM: моки в `mocks/`.

Все упрощения отражены в README и ADR. Для миграции на прод нужен отдельный набор работ (ADR будут добавлены на следующих этапах).
