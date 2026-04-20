# syntax=docker/dockerfile:1.6

# Единый Dockerfile для всех Go-микросервисов. Нужный сервис выбирается
# через build-arg SERVICE (см. docker-compose.yml).

FROM golang:1.22-alpine AS builder

ARG SERVICE
RUN test -n "$SERVICE" || (echo "build-arg SERVICE is required" && false)

WORKDIR /src

# Кэшируем зависимости
COPY go.mod go.sum* ./
RUN go mod download || true

COPY . .

# Собираем конкретный сервис
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
    -o /out/app ./cmd/${SERVICE}

# ---

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/app /app

USER nonroot:nonroot
EXPOSE 8000-8999

ENTRYPOINT ["/app"]
