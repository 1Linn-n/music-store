// Package metrics — общие Prometheus-метрики для Go-сервисов.
//
// HTTP-метрики экспортируются всеми сервисами автоматически через
// httpserver.New: счётчик запросов и гистограмма длительности с
// разбивкой по service/method/path/status. Бизнес-счётчики сервисы
// регистрируют сами (см. OrdersCreated в order-service).
package metrics

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// HTTPRequests — общее число HTTP-запросов.
var HTTPRequests = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "http_requests_total",
	Help: "Total HTTP requests processed by the service.",
}, []string{"service", "method", "path", "status"})

// HTTPDuration — длительность обработки HTTP-запроса.
var HTTPDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "http_request_duration_seconds",
	Help:    "HTTP request latency in seconds.",
	Buckets: prometheus.DefBuckets,
}, []string{"service", "method", "path"})

// OrdersCreated — бизнес-счётчик созданных заказов (order-service).
var OrdersCreated = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "orders_created_total",
	Help: "Total number of orders created (status = pending on creation).",
}, []string{"status"})

// GinMiddleware возвращает gin-middleware, пишущий http_* метрики.
// В качестве path используется матч маршрута (c.FullPath),
// чтобы не создавать кардинальность по :id.
func GinMiddleware(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		path := c.FullPath()
		if path == "" {
			path = "unmatched"
		}
		status := strconv.Itoa(c.Writer.Status())

		HTTPRequests.WithLabelValues(serviceName, c.Request.Method, path, status).Inc()
		HTTPDuration.WithLabelValues(serviceName, c.Request.Method, path).Observe(time.Since(start).Seconds())
	}
}
