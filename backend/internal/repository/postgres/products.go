package postgres

import (
	"context"
	"fmt"
	"strings"

	"marketplace/internal/domain"
	"marketplace/internal/repository/postgres/sqlcdb"
)

func (s *Store) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := s.q.ListCategories(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Category, len(rows))
	for i, c := range rows {
		out[i] = domain.Category{ID: c.ID, Slug: c.Slug, Name: c.Name}
	}
	return out, nil
}

func (s *Store) CategoryExists(ctx context.Context, id int64) (bool, error) {
	ok, err := s.q.CategoryExists(ctx, id)
	return ok, mapErr(err)
}

func (s *Store) CreateProduct(ctx context.Context, sellerID int64, in domain.ProductInput) (int64, error) {
	id, err := s.q.CreateProduct(ctx, sqlcdb.CreateProductParams{
		SellerID:    sellerID,
		CategoryID:  in.CategoryID,
		Title:       in.Title,
		Description: in.Description,
		PriceCents:  in.PriceCents,
	})
	return id, mapErr(err)
}

func (s *Store) GetProduct(ctx context.Context, id int64) (domain.Product, error) {
	r, err := s.q.GetProduct(ctx, id)
	if err != nil {
		return domain.Product{}, mapErr(err)
	}
	items := []domain.Product{{
		ID:          r.ID,
		Title:       r.Title,
		Description: r.Description,
		PriceCents:  r.PriceCents,
		Category:    domain.Category{ID: r.CategoryID, Slug: r.CategorySlug, Name: r.CategoryName},
		Seller:      domain.Seller{ID: r.SellerID, Email: r.SellerEmail},
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}}
	if err := s.attachImages(ctx, items); err != nil {
		return domain.Product{}, err
	}
	return items[0], nil
}

func (s *Store) GetProductSellerID(ctx context.Context, id int64) (int64, error) {
	sellerID, err := s.q.GetProductSellerID(ctx, id)
	return sellerID, mapErr(err)
}

func (s *Store) UpdateProduct(ctx context.Context, id int64, in domain.ProductInput) error {
	n, err := s.q.UpdateProduct(ctx, sqlcdb.UpdateProductParams{
		ID:          id,
		Title:       in.Title,
		Description: in.Description,
		PriceCents:  in.PriceCents,
		CategoryID:  in.CategoryID,
	})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// DeleteProduct в одной транзакции получает ключи изображений и удаляет товар
// (строки product_images удаляются каскадно).
func (s *Store) DeleteProduct(ctx context.Context, id int64) ([]string, error) {
	var keys []string
	err := s.inTx(ctx, func(q *sqlcdb.Queries) error {
		var err error
		keys, err = q.ListProductImageKeys(ctx, id)
		if err != nil {
			return mapErr(err)
		}
		n, err := q.DeleteProduct(ctx, id)
		if err != nil {
			return mapErr(err)
		}
		if n == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return keys, nil
}

// likeEscaper экранирует спецсимволы LIKE, чтобы «%» и «_» в запросе искались буквально.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ContainsPattern строит шаблон для ILIKE: поиск подстроки без учёта регистра.
func ContainsPattern(query string) *string {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	p := "%" + likeEscaper.Replace(query) + "%"
	return &p
}

func (s *Store) SearchProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int64, error) {
	pattern := ContainsPattern(f.Query)
	total, err := s.q.CountProducts(ctx, sqlcdb.CountProductsParams{
		TitlePattern: pattern,
		CategoryID:   f.CategoryID,
		MinPrice:     f.MinPrice,
		MaxPrice:     f.MaxPrice,
		SellerID:     f.SellerID,
		FavoriteOf:   f.FavoriteOf,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count products: %w", mapErr(err))
	}
	if total == 0 {
		return []domain.Product{}, 0, nil
	}
	rows, err := s.q.SearchProducts(ctx, sqlcdb.SearchProductsParams{
		TitlePattern: pattern,
		CategoryID:   f.CategoryID,
		MinPrice:     f.MinPrice,
		MaxPrice:     f.MaxPrice,
		SellerID:     f.SellerID,
		FavoriteOf:   f.FavoriteOf,
		Sort:         f.Sort,
		PageLimit:    int32(f.PageSize),
		PageOffset:   int32((f.Page - 1) * f.PageSize),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("search products: %w", mapErr(err))
	}
	items := make([]domain.Product, len(rows))
	for i, r := range rows {
		items[i] = domain.Product{
			ID:          r.ID,
			Title:       r.Title,
			Description: r.Description,
			PriceCents:  r.PriceCents,
			Category:    domain.Category{ID: r.CategoryID, Slug: r.CategorySlug, Name: r.CategoryName},
			Seller:      domain.Seller{ID: r.SellerID, Email: r.SellerEmail},
			CreatedAt:   r.CreatedAt,
			UpdatedAt:   r.UpdatedAt,
		}
	}
	if err := s.attachImages(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// attachImages загружает изображения для всех товаров одним запросом (без N+1).
func (s *Store) attachImages(ctx context.Context, items []domain.Product) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int64, len(items))
	idx := make(map[int64]int, len(items))
	for i, p := range items {
		ids[i] = p.ID
		idx[p.ID] = i
		items[i].Images = []domain.Image{}
	}
	rows, err := s.q.ListImagesByProductIDs(ctx, ids)
	if err != nil {
		return fmt.Errorf("list images: %w", mapErr(err))
	}
	for _, r := range rows {
		i := idx[r.ProductID]
		items[i].Images = append(items[i].Images, toImage(r))
	}
	return nil
}

func (s *Store) AddFavorite(ctx context.Context, userID, productID int64) error {
	return mapErr(s.q.AddFavorite(ctx, sqlcdb.AddFavoriteParams{UserID: userID, ProductID: productID}))
}

func (s *Store) RemoveFavorite(ctx context.Context, userID, productID int64) error {
	return mapErr(s.q.RemoveFavorite(ctx, sqlcdb.RemoveFavoriteParams{UserID: userID, ProductID: productID}))
}

func (s *Store) FavoriteProductIDs(ctx context.Context, userID int64, productIDs []int64) (map[int64]bool, error) {
	ids, err := s.q.ListFavoriteProductIDs(ctx, sqlcdb.ListFavoriteProductIDsParams{UserID: userID, ProductIds: productIDs})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}
