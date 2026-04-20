# Backend

Go-микросервисы MusicStore. Все сервисы собраны в одном Go-модуле (`go.mod`),
разделены по точкам входа в `cmd/`.

## Сервисы

| Сервис | Порт | Назначение | Этап |
|---|---|---|---|
| `auth-service` | 8001 | Регистрация, вход, JWT, OAuth | 1, 5 |
| `catalog-service` | 8002 | Товары, категории, поиск в ES | 1, 4 |
| `cart-service` | 8003 | Корзина | 2 |
| `order-service` | 8004 | Заказы, статусы | 2, 3 |
| `payment-service` | 8005 | Платежи, webhook'и | 2 |
| `review-service` | 8006 | Отзывы, рейтинги | 3 |
| `notification-service` | 8007 | Consumer RabbitMQ → FCM | 3 |
| `analytics-service` | 8008 | Агрегаты, метрики | 4 |

## Структура

```
backend/
├── cmd/               # точки входа сервисов
├── internal/
│   ├── config/        # загрузка env
│   ├── logger/        # zerolog
│   ├── httpserver/    # общий gin-шаблон
│   ├── database/      # pgx пул
│   └── auth/          # JWT middleware
├── pkg/               # shared утилиты (позже вынесём в отдельные модули)
├── api/openapi.yaml   # контракт
├── migrations/        # SQL миграции
├── go.mod
├── Dockerfile
└── .golangci.yml
```

## Локальный запуск

```bash
# из корня проекта
make up              # весь стек
make logs            # посмотреть логи
curl http://localhost:8001/healthz   # auth-service
curl http://localhost:8002/healthz   # catalog-service
```

## Тесты и линт

```bash
cd backend
go test ./... -cover
golangci-lint run
```
