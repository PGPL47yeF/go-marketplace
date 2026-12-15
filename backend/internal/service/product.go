package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"marketplace/internal/domain"
)

const (
	maxTitleLen       = 200
	minTitleLen       = 3
	maxDescriptionLen = 5000
	maxPriceCents     = 100_000_000_00 // 100 млн ₽
	maxQueryLen       = 100

	DefaultPageSize = 20
	MaxPageSize     = 100
)

type ProductService struct {
	repo    ProductRepository
	storage ImageStorage
	limits  ImageLimits
	log     *slog.Logger
}

func NewProductService(repo ProductRepository, storage ImageStorage, limits ImageLimits, log *slog.Logger) *ProductService {
	if log == nil {
		log = slog.Default()
	}
	return &ProductService{repo: repo, storage: storage, limits: limits, log: log}
}

func (s *ProductService) Categories(ctx context.Context) ([]domain.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *ProductService) validateInput(ctx context.Context, in *domain.ProductInput) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)

	verr := domain.NewValidationError()
	switch n := utf8.RuneCountInString(in.Title); {
	case n == 0:
		verr.Add("title", "обязательное поле")
	case n < minTitleLen:
		verr.Add("title", fmt.Sprintf("минимум %d символа", minTitleLen))
	case n > maxTitleLen:
		verr.Add("title", fmt.Sprintf("максимум %d символов", maxTitleLen))
	}
	if utf8.RuneCountInString(in.Description) > maxDescriptionLen {
		verr.Add("description", fmt.Sprintf("максимум %d символов", maxDescriptionLen))
	}
	switch {
	case in.PriceCents <= 0:
		verr.Add("price", "цена должна быть больше нуля")
	case in.PriceCents > maxPriceCents:
		verr.Add("price", "слишком большая цена")
	}
	if in.CategoryID <= 0 {
		verr.Add("category_id", "обязательное поле")
	} else {
		ok, err := s.repo.CategoryExists(ctx, in.CategoryID)
		if err != nil {
			return fmt.Errorf("check category: %w", err)
		}
		if !ok {
			verr.Add("category_id", "категория не найдена")
		}
	}
	return verr.OrNil()
}

func (s *ProductService) Create(ctx context.Context, userID int64, in domain.ProductInput) (domain.Product, error) {
	if err := s.validateInput(ctx, &in); err != nil {
		return domain.Product{}, err
	}
	id, err := s.repo.CreateProduct(ctx, userID, in)
	if err != nil {
		return domain.Product{}, fmt.Errorf("create product: %w", err)
	}
	return s.Get(ctx, id, &userID)
}

// Get возвращает товар; viewerID (может быть nil) нужен, чтобы отметить избранное.
func (s *ProductService) Get(ctx context.Context, id int64, viewerID *int64) (domain.Product, error) {
	p, err := s.repo.GetProduct(ctx, id)
	if err != nil {
		return domain.Product{}, err
	}
	items := []domain.Product{p}
	if err := s.decorate(ctx, items, viewerID); err != nil {
		return domain.Product{}, err
	}
	return items[0], nil
}

// ensureOwner проверяет, что товар существует и принадлежит пользователю.
func (s *ProductService) ensureOwner(ctx context.Context, userID, productID int64) error {
	sellerID, err := s.repo.GetProductSellerID(ctx, productID)
	if err != nil {
		return err
	}
	if sellerID != userID {
		return domain.ErrForbidden
	}
	return nil
}

func (s *ProductService) Update(ctx context.Context, userID, id int64, in domain.ProductInput) (domain.Product, error) {
	if err := s.ensureOwner(ctx, userID, id); err != nil {
		return domain.Product{}, err
	}
	if err := s.validateInput(ctx, &in); err != nil {
		return domain.Product{}, err
	}
	if err := s.repo.UpdateProduct(ctx, id, in); err != nil {
		return domain.Product{}, fmt.Errorf("update product: %w", err)
	}
	return s.Get(ctx, id, &userID)
}

// Delete удаляет товар. Записи об изображениях удаляются каскадно в той же транзакции,
// а файлы из MinIO — после коммита: если хранилище недоступно, товар всё равно удалится,
// а «осиротевшие» объекты будут залогированы.
func (s *ProductService) Delete(ctx context.Context, userID, id int64) error {
	if err := s.ensureOwner(ctx, userID, id); err != nil {
		return err
	}
	keys, err := s.repo.DeleteProduct(ctx, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	for _, key := range keys {
		if err := s.storage.Delete(context.WithoutCancel(ctx), key); err != nil {
			s.log.ErrorContext(ctx, "failed to delete image object", "key", key, "product_id", id, "error", err)
		}
	}
	return nil
}

// NormalizeFilter проверяет и дополняет параметры поиска значениями по умолчанию.
func NormalizeFilter(f domain.ProductFilter) (domain.ProductFilter, error) {
	verr := domain.NewValidationError()
	f.Query = strings.TrimSpace(f.Query)
	if utf8.RuneCountInString(f.Query) > maxQueryLen {
		verr.Add("q", fmt.Sprintf("максимум %d символов", maxQueryLen))
	}
	if f.Page == 0 {
		f.Page = 1
	}
	if f.Page < 1 {
		verr.Add("page", "должно быть >= 1")
	}
	if f.PageSize == 0 {
		f.PageSize = DefaultPageSize
	}
	if f.PageSize < 1 || f.PageSize > MaxPageSize {
		verr.Add("page_size", fmt.Sprintf("должно быть от 1 до %d", MaxPageSize))
	}
	if f.MinPrice != nil && *f.MinPrice < 0 {
		verr.Add("min_price", "не может быть отрицательной")
	}
	if f.MaxPrice != nil && *f.MaxPrice < 0 {
		verr.Add("max_price", "не может быть отрицательной")
	}
	if f.MinPrice != nil && f.MaxPrice != nil && *f.MinPrice > *f.MaxPrice {
		verr.Add("max_price", "должна быть не меньше min_price")
	}
	switch f.Sort {
	case "":
		f.Sort = domain.SortNewest
	case domain.SortNewest, domain.SortOldest, domain.SortPriceAsc, domain.SortPriceDesc:
	default:
		verr.Add("sort", "допустимо: newest, oldest, price_asc, price_desc")
	}
	return f, verr.OrNil()
}

func (s *ProductService) Search(ctx context.Context, f domain.ProductFilter, viewerID *int64) (domain.ProductPage, error) {
	f, err := NormalizeFilter(f)
	if err != nil {
		return domain.ProductPage{}, err
	}
	items, total, err := s.repo.SearchProducts(ctx, f)
	if err != nil {
		return domain.ProductPage{}, fmt.Errorf("search products: %w", err)
	}
	if err := s.decorate(ctx, items, viewerID); err != nil {
		return domain.ProductPage{}, err
	}
	return domain.ProductPage{Items: items, Total: total, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *ProductService) AddFavorite(ctx context.Context, userID, productID int64) error {
	return s.repo.AddFavorite(ctx, userID, productID)
}

func (s *ProductService) RemoveFavorite(ctx context.Context, userID, productID int64) error {
	return s.repo.RemoveFavorite(ctx, userID, productID)
}

// decorate проставляет URL изображений и флаг «в избранном».
func (s *ProductService) decorate(ctx context.Context, items []domain.Product, viewerID *int64) error {
	for i := range items {
		for j := range items[i].Images {
			items[i].Images[j].URL = s.storage.URL(items[i].Images[j].ObjectKey)
		}
	}
	if viewerID == nil || len(items) == 0 {
		return nil
	}
	ids := make([]int64, len(items))
	for i, p := range items {
		ids[i] = p.ID
	}
	fav, err := s.repo.FavoriteProductIDs(ctx, *viewerID, ids)
	if err != nil {
		return fmt.Errorf("load favorites: %w", err)
	}
	for i := range items {
		items[i].IsFavorite = fav[items[i].ID]
	}
	return nil
}
