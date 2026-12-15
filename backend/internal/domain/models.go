package domain

import "time"

type User struct {
	ID           int64
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

type Category struct {
	ID   int64
	Slug string
	Name string
}

type Seller struct {
	ID    int64
	Email string
}

type Image struct {
	ID          int64
	ProductID   int64
	ObjectKey   string
	ContentType string
	SizeBytes   int64
	Position    int32
	URL         string
	CreatedAt   time.Time
}

type Product struct {
	ID          int64
	Title       string
	Description string
	PriceCents  int64
	Category    Category
	Seller      Seller
	Images      []Image
	IsFavorite  bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProductInput — данные, которые пользователь задаёт при создании/редактировании товара.
type ProductInput struct {
	Title       string
	Description string
	PriceCents  int64
	CategoryID  int64
}

// Варианты сортировки каталога.
const (
	SortNewest    = "newest"
	SortOldest    = "oldest"
	SortPriceAsc  = "price_asc"
	SortPriceDesc = "price_desc"
)

// ProductFilter — параметры поиска. Nil-указатель означает «фильтр не задан».
type ProductFilter struct {
	Query      string
	CategoryID *int64
	MinPrice   *int64
	MaxPrice   *int64
	SellerID   *int64
	FavoriteOf *int64
	Sort       string
	Page       int
	PageSize   int
}

type ProductPage struct {
	Items    []Product
	Total    int64
	Page     int
	PageSize int
}

func (p ProductPage) TotalPages() int {
	if p.PageSize <= 0 {
		return 0
	}
	return int((p.Total + int64(p.PageSize) - 1) / int64(p.PageSize))
}
