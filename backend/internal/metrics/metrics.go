// Package metrics описывает метрики Prometheus приложения.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

type Metrics struct {
	Registry        *prometheus.Registry
	HTTPRequests    *prometheus.CounterVec
	HTTPDuration    *prometheus.HistogramVec
	HTTPInFlight    prometheus.Gauge
	UsersRegistered prometheus.Counter
	LoginFailures   prometheus.Counter
	ProductsCreated prometheus.Counter
	ImagesUploaded  prometheus.Counter
	ImageBytes      prometheus.Counter
}

func New() *Metrics {
	reg := prometheus.NewRegistry()
	m := &Metrics{
		Registry: reg,
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Количество HTTP-запросов.",
		}, []string{"method", "route", "status"}),
		HTTPDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Длительность обработки HTTP-запросов.",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
		}, []string{"method", "route"}),
		HTTPInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Запросы в обработке.",
		}),
		UsersRegistered: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "marketplace_users_registered_total", Help: "Зарегистрировано пользователей.",
		}),
		LoginFailures: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "marketplace_login_failures_total", Help: "Неудачные попытки входа.",
		}),
		ProductsCreated: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "marketplace_products_created_total", Help: "Создано товаров.",
		}),
		ImagesUploaded: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "marketplace_images_uploaded_total", Help: "Загружено изображений.",
		}),
		ImageBytes: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "marketplace_image_upload_bytes_total", Help: "Объём загруженных изображений в байтах.",
		}),
	}
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.HTTPRequests, m.HTTPDuration, m.HTTPInFlight,
		m.UsersRegistered, m.LoginFailures, m.ProductsCreated, m.ImagesUploaded, m.ImageBytes,
	)
	return m
}
