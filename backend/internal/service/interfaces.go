// Package service содержит бизнес-логику. Он не знает ни про HTTP, ни про конкретную БД:
// зависимости описаны интерфейсами ниже, моки для тестов генерирует mockery.
package service

import (
	"context"
	"io"
	"time"

	"marketplace/internal/domain"
)

type UserRepository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUserByID(ctx context.Context, id int64) (domain.User, error)
	SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	// ConsumeRefreshToken удаляет токен и возвращает его владельца (одноразовое использование).
	ConsumeRefreshToken(ctx context.Context, tokenHash string) (userID int64, expiresAt time.Time, err error)
	DeleteRefreshToken(ctx context.Context, tokenHash string) error
}

type ProductRepository interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
	CategoryExists(ctx context.Context, id int64) (bool, error)

	CreateProduct(ctx context.Context, sellerID int64, in domain.ProductInput) (int64, error)
	// GetProduct возвращает товар вместе с изображениями (без URL).
	GetProduct(ctx context.Context, id int64) (domain.Product, error)
	GetProductSellerID(ctx context.Context, id int64) (int64, error)
	UpdateProduct(ctx context.Context, id int64, in domain.ProductInput) error
	// DeleteProduct удаляет товар и возвращает ключи его изображений в хранилище.
	DeleteProduct(ctx context.Context, id int64) ([]string, error)
	SearchProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int64, error)

	CountProductImages(ctx context.Context, productID int64) (int64, error)
	CreateProductImage(ctx context.Context, img domain.Image) (domain.Image, error)
	// DeleteProductImage удаляет запись и возвращает ключ объекта в хранилище.
	DeleteProductImage(ctx context.Context, productID, imageID int64) (string, error)

	AddFavorite(ctx context.Context, userID, productID int64) error
	RemoveFavorite(ctx context.Context, userID, productID int64) error
	FavoriteProductIDs(ctx context.Context, userID int64, productIDs []int64) (map[int64]bool, error)
}

// ImageStorage — объектное хранилище (MinIO/S3).
type ImageStorage interface {
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Delete(ctx context.Context, key string) error
	URL(key string) string
}
