package postgres

import (
	"context"

	"marketplace/internal/domain"
	"marketplace/internal/repository/postgres/sqlcdb"
)

func toImage(r sqlcdb.ProductImage) domain.Image {
	return domain.Image{
		ID:          r.ID,
		ProductID:   r.ProductID,
		ObjectKey:   r.ObjectKey,
		ContentType: r.ContentType,
		SizeBytes:   r.SizeBytes,
		Position:    r.Position,
		CreatedAt:   r.CreatedAt,
	}
}

func (s *Store) CountProductImages(ctx context.Context, productID int64) (int64, error) {
	n, err := s.q.CountProductImages(ctx, productID)
	return n, mapErr(err)
}

func (s *Store) CreateProductImage(ctx context.Context, img domain.Image) (domain.Image, error) {
	r, err := s.q.CreateProductImage(ctx, sqlcdb.CreateProductImageParams{
		ProductID:   img.ProductID,
		ObjectKey:   img.ObjectKey,
		ContentType: img.ContentType,
		SizeBytes:   img.SizeBytes,
	})
	if err != nil {
		return domain.Image{}, mapErr(err)
	}
	return toImage(r), nil
}

func (s *Store) DeleteProductImage(ctx context.Context, productID, imageID int64) (string, error) {
	key, err := s.q.DeleteProductImage(ctx, sqlcdb.DeleteProductImageParams{ID: imageID, ProductID: productID})
	return key, mapErr(err)
}
