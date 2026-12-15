//go:build integration

// Package integration поднимает настоящие PostgreSQL и MinIO в Docker (Testcontainers)
// и прогоняет сценарии через HTTP API целиком.
// Запуск: go test -tags=integration ./internal/integration/...
package integration

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcminio "github.com/testcontainers/testcontainers-go/modules/minio"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"marketplace/internal/auth"
	"marketplace/internal/httpapi"
	"marketplace/internal/metrics"
	"marketplace/internal/repository/postgres"
	"marketplace/internal/service"
	"marketplace/internal/storage"
)

const (
	postgresImage = "postgres:16-alpine"
	minioImage    = "pgsty/minio:RELEASE.2026-08-04T00-00-00Z" // сборка MinIO (официальный образ удалён с Docker Hub)
	maxImageBytes = 64 << 10
)

var (
	server  *httptest.Server
	objects *storage.MinioStorage
)

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "integration setup failed:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func run(m *testing.M) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	pg, err := tcpostgres.Run(ctx, postgresImage,
		tcpostgres.WithDatabase("marketplace"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		return 0, fmt.Errorf("start postgres: %w", err)
	}
	defer func() { _ = testcontainers.TerminateContainer(pg) }()

	mc, err := tcminio.Run(ctx, minioImage,
		tcminio.WithUsername("minioadmin"),
		tcminio.WithPassword("minioadmin"),
	)
	if err != nil {
		return 0, fmt.Errorf("start minio: %w", err)
	}
	defer func() { _ = testcontainers.TerminateContainer(mc) }()

	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return 0, err
	}
	pool, err := postgres.Connect(ctx, dsn, 10, 5*time.Second)
	if err != nil {
		return 0, err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool); err != nil {
		return 0, err
	}

	endpoint, err := mc.ConnectionString(ctx)
	if err != nil {
		return 0, err
	}
	objects, err = storage.NewMinio(ctx, storage.Config{
		Endpoint:  endpoint,
		AccessKey: "minioadmin",
		SecretKey: "minioadmin",
		Bucket:    "test-images",
		PublicURL: "http://" + endpoint + "/test-images",
		Timeout:   10 * time.Second,
	})
	if err != nil {
		return 0, err
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := postgres.NewStore(pool)
	server = httptest.NewServer(httpapi.NewRouter(httpapi.Deps{
		Auth: service.NewAuthService(store, auth.NewJWTManager(strings.Repeat("i", 32), time.Minute), time.Hour),
		Products: service.NewProductService(store, objects, service.ImageLimits{
			MaxSizeBytes:        maxImageBytes,
			MaxImagesPerProduct: 3,
		}, logger),
		Metrics:       metrics.New(),
		Logger:        logger,
		MaxImageBytes: maxImageBytes,
	}))
	defer server.Close()

	return m.Run(), nil
}
