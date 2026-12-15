package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"

	"marketplace/internal/domain"
)

type ImageLimits struct {
	MaxSizeBytes       int64
	MaxImagesPerProduct int
}

// allowedImageTypes — тип определяется по содержимому файла (magic bytes),
// а не по заголовку Content-Type от клиента, который легко подделать.
var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func ImageObjectKey(productID int64, ext string) string {
	return fmt.Sprintf("products/%d/%s%s", productID, uuid.NewString(), ext)
}

// AddImage загружает изображение к товару владельца.
// Порядок: проверки -> загрузка в MinIO -> запись в PostgreSQL.
// Если запись в БД не удалась, загруженный объект удаляется (компенсация).
func (s *ProductService) AddImage(ctx context.Context, userID, productID int64, r io.Reader) (domain.Image, error) {
	if err := s.ensureOwner(ctx, userID, productID); err != nil {
		return domain.Image{}, err
	}
	count, err := s.repo.CountProductImages(ctx, productID)
	if err != nil {
		return domain.Image{}, fmt.Errorf("count images: %w", err)
	}
	if count >= int64(s.limits.MaxImagesPerProduct) {
		verr := domain.NewValidationError()
		verr.Add("image", fmt.Sprintf("не больше %d изображений на товар", s.limits.MaxImagesPerProduct))
		return domain.Image{}, verr
	}

	// Читаем не больше лимита + 1 байт, чтобы надёжно определить превышение размера.
	data, err := io.ReadAll(io.LimitReader(r, s.limits.MaxSizeBytes+1))
	if err != nil {
		return domain.Image{}, fmt.Errorf("read image: %w", err)
	}
	verr := domain.NewValidationError()
	if len(data) == 0 {
		verr.Add("image", "пустой файл")
		return domain.Image{}, verr
	}
	if int64(len(data)) > s.limits.MaxSizeBytes {
		verr.Add("image", fmt.Sprintf("файл больше %d МБ", s.limits.MaxSizeBytes>>20))
		return domain.Image{}, verr
	}
	contentType := http.DetectContentType(data)
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		verr.Add("image", "допустимые форматы: JPEG, PNG, WebP")
		return domain.Image{}, verr
	}

	key := ImageObjectKey(productID, ext)
	if err := s.storage.Put(ctx, key, bytes.NewReader(data), int64(len(data)), contentType); err != nil {
		return domain.Image{}, fmt.Errorf("upload image: %w", err)
	}
	img, err := s.repo.CreateProductImage(ctx, domain.Image{
		ProductID:   productID,
		ObjectKey:   key,
		ContentType: contentType,
		SizeBytes:   int64(len(data)),
	})
	if err != nil {
		if delErr := s.storage.Delete(context.WithoutCancel(ctx), key); delErr != nil {
			s.log.ErrorContext(ctx, "failed to cleanup uploaded image", "key", key, "error", delErr)
		}
		return domain.Image{}, fmt.Errorf("save image: %w", err)
	}
	img.URL = s.storage.URL(img.ObjectKey)
	return img, nil
}

// DeleteImage удаляет изображение: сначала запись в БД, затем объект в MinIO.
func (s *ProductService) DeleteImage(ctx context.Context, userID, productID, imageID int64) error {
	if err := s.ensureOwner(ctx, userID, productID); err != nil {
		return err
	}
	key, err := s.repo.DeleteProductImage(ctx, productID, imageID)
	if err != nil {
		return err
	}
	if err := s.storage.Delete(context.WithoutCancel(ctx), key); err != nil {
		s.log.ErrorContext(ctx, "failed to delete image object", "key", key, "error", err)
	}
	return nil
}
