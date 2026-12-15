// Package httpapi — REST API поверх сервисного слоя.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"marketplace/internal/metrics"
	"marketplace/internal/service"
)

type Deps struct {
	Auth           *service.AuthService
	Products       *service.ProductService
	Metrics        *metrics.Metrics
	Logger         *slog.Logger
	Ready          func(ctx context.Context) error
	CORSOrigins    []string
	RequestTimeout time.Duration
	MaxImageBytes  int64
}

type handler struct {
	auth          *service.AuthService
	products      *service.ProductService
	metrics       *metrics.Metrics
	log           *slog.Logger
	maxImageBytes int64
}

func NewRouter(d Deps) http.Handler {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.Metrics == nil {
		d.Metrics = metrics.New()
	}
	if d.RequestTimeout == 0 {
		d.RequestTimeout = 15 * time.Second
	}
	if d.MaxImageBytes == 0 {
		d.MaxImageBytes = 5 << 20
	}
	h := &handler{
		auth:          d.Auth,
		products:      d.Products,
		metrics:       d.Metrics,
		log:           d.Logger,
		maxImageBytes: d.MaxImageBytes,
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(h.logRequests)
	r.Use(h.recoverPanics)
	r.Use(h.instrument)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: d.CORSOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowedHeaders: []string{"Authorization", "Content-Type", "X-Request-Id"},
		ExposedHeaders: []string{"X-Request-Id"},
		MaxAge:         300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if d.Ready != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			if err := d.Ready(ctx); err != nil {
				h.log.WarnContext(r.Context(), "readiness check failed", "error", err)
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})
	r.Handle("/metrics", promhttp.HandlerFor(d.Metrics.Registry, promhttp.HandlerOpts{}))

	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.Timeout(d.RequestTimeout))
		r.Use(h.optionalAuth)

		r.Get("/docs", serveSwaggerUI)
		r.Get("/openapi.yaml", serveOpenAPI)

		r.Post("/auth/register", h.register)
		r.Post("/auth/login", h.login)
		r.Post("/auth/refresh", h.refresh)
		r.Post("/auth/logout", h.logout)

		r.Get("/categories", h.listCategories)
		r.Get("/products", h.listProducts)
		r.Get("/products/{id}", h.getProduct)

		r.Group(func(r chi.Router) {
			r.Use(h.requireAuth)
			r.Get("/me", h.me)
			r.Get("/me/products", h.myProducts)
			r.Get("/me/favorites", h.myFavorites)

			r.Post("/products", h.createProduct)
			r.Put("/products/{id}", h.updateProduct)
			r.Delete("/products/{id}", h.deleteProduct)

			r.Post("/products/{id}/images", h.uploadImage)
			r.Delete("/products/{id}/images/{imageID}", h.deleteImage)

			r.Put("/products/{id}/favorite", h.addFavorite)
			r.Delete("/products/{id}/favorite", h.removeFavorite)
		})
	})
	return r
}
