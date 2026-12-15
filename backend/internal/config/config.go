// Package config читает конфигурацию приложения из переменных окружения.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr        string
	LogLevel        string
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	CORSOrigins     []string

	DatabaseURL    string
	DBMaxConns     int32
	DBTimeout      time.Duration
	MigrateOnStart bool

	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	S3Bucket    string
	S3UseSSL    bool
	S3PublicURL string
	S3Timeout   time.Duration

	MaxImageSize        int64
	MaxImagesPerProduct int
}

// Load собирает конфигурацию; все ошибки возвращаются разом.
func Load() (Config, error) {
	var errs []error
	p := parser{errs: &errs}

	cfg := Config{
		HTTPAddr:        p.str("HTTP_ADDR", ":8080"),
		LogLevel:        p.str("LOG_LEVEL", "info"),
		RequestTimeout:  p.duration("REQUEST_TIMEOUT", 15*time.Second),
		ShutdownTimeout: p.duration("SHUTDOWN_TIMEOUT", 10*time.Second),
		CORSOrigins:     p.list("CORS_ORIGINS", []string{"http://localhost:3000", "http://localhost:5173"}),

		DatabaseURL:    p.required("DATABASE_URL"),
		DBMaxConns:     int32(p.integer("DB_MAX_CONNS", 10)),
		DBTimeout:      p.duration("DB_TIMEOUT", 5*time.Second),
		MigrateOnStart: p.boolean("MIGRATE_ON_START", true),

		JWTSecret:       p.required("JWT_SECRET"),
		AccessTokenTTL:  p.duration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL: p.duration("REFRESH_TOKEN_TTL", 30*24*time.Hour),

		S3Endpoint:  p.required("S3_ENDPOINT"),
		S3AccessKey: p.required("S3_ACCESS_KEY"),
		S3SecretKey: p.required("S3_SECRET_KEY"),
		S3Bucket:    p.str("S3_BUCKET", "product-images"),
		S3UseSSL:    p.boolean("S3_USE_SSL", false),
		S3PublicURL: p.str("S3_PUBLIC_URL", ""),
		S3Timeout:   p.duration("S3_TIMEOUT", 10*time.Second),

		MaxImageSize:        int64(p.integer("MAX_IMAGE_SIZE_BYTES", 5<<20)),
		MaxImagesPerProduct: p.integer("MAX_IMAGES_PER_PRODUCT", 10),
	}

	if cfg.JWTSecret != "" && len(cfg.JWTSecret) < 32 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 32 characters"))
	}
	if cfg.S3PublicURL == "" {
		scheme := "http"
		if cfg.S3UseSSL {
			scheme = "https"
		}
		cfg.S3PublicURL = fmt.Sprintf("%s://%s/%s", scheme, cfg.S3Endpoint, cfg.S3Bucket)
	}
	cfg.S3PublicURL = strings.TrimRight(cfg.S3PublicURL, "/")

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}

type parser struct {
	errs *[]error
}

func (p parser) str(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func (p parser) required(key string) string {
	v := p.str(key, "")
	if v == "" {
		*p.errs = append(*p.errs, fmt.Errorf("%s is required", key))
	}
	return v
}

func (p parser) integer(key string, def int) int {
	v := p.str(key, "")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*p.errs = append(*p.errs, fmt.Errorf("%s: invalid integer %q", key, v))
		return def
	}
	return n
}

func (p parser) boolean(key string, def bool) bool {
	v := p.str(key, "")
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		*p.errs = append(*p.errs, fmt.Errorf("%s: invalid bool %q", key, v))
		return def
	}
	return b
}

func (p parser) duration(key string, def time.Duration) time.Duration {
	v := p.str(key, "")
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		*p.errs = append(*p.errs, fmt.Errorf("%s: invalid duration %q", key, v))
		return def
	}
	return d
}

func (p parser) list(key string, def []string) []string {
	v := p.str(key, "")
	if v == "" {
		return def
	}
	var out []string
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}
