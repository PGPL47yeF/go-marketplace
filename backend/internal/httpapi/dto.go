package httpapi

import (
	"math"
	"time"

	"marketplace/internal/domain"
	"marketplace/internal/service"
)

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type userDTO struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type tokensDTO struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

type authResponse struct {
	User userDTO `json:"user"`
	tokensDTO
}

type categoryDTO struct {
	ID   int64  `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type sellerDTO struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

type imageDTO struct {
	ID          int64     `json:"id"`
	URL         string    `json:"url"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	Position    int32     `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
}

type productDTO struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Price       float64     `json:"price"`
	PriceCents  int64       `json:"price_cents"`
	Category    categoryDTO `json:"category"`
	Seller      sellerDTO   `json:"seller"`
	Images      []imageDTO  `json:"images"`
	IsFavorite  bool        `json:"is_favorite"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type productPageDTO struct {
	Items      []productDTO `json:"items"`
	Total      int64        `json:"total"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
	TotalPages int          `json:"total_pages"`
}

// productRequest — тело запроса создания/редактирования. Цена — в рублях (до копеек).
type productRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Price       *float64 `json:"price"`
	CategoryID  int64    `json:"category_id"`
}

func (r productRequest) toInput() domain.ProductInput {
	var cents int64
	if r.Price != nil {
		cents = rublesToCents(*r.Price)
	}
	return domain.ProductInput{
		Title:       r.Title,
		Description: r.Description,
		PriceCents:  cents,
		CategoryID:  r.CategoryID,
	}
}

func rublesToCents(v float64) int64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e15 {
		return -1
	}
	return int64(math.Round(v * 100))
}

func toUserDTO(u domain.User) userDTO {
	return userDTO{ID: u.ID, Email: u.Email, CreatedAt: u.CreatedAt}
}

func toTokensDTO(t service.TokenPair) tokensDTO {
	return tokensDTO{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(t.ExpiresIn.Seconds()),
	}
}

func toCategoryDTO(c domain.Category) categoryDTO {
	return categoryDTO{ID: c.ID, Slug: c.Slug, Name: c.Name}
}

func toImageDTO(i domain.Image) imageDTO {
	return imageDTO{
		ID:          i.ID,
		URL:         i.URL,
		ContentType: i.ContentType,
		SizeBytes:   i.SizeBytes,
		Position:    i.Position,
		CreatedAt:   i.CreatedAt,
	}
}

func toProductDTO(p domain.Product) productDTO {
	images := make([]imageDTO, len(p.Images))
	for i, img := range p.Images {
		images[i] = toImageDTO(img)
	}
	return productDTO{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Price:       float64(p.PriceCents) / 100,
		PriceCents:  p.PriceCents,
		Category:    toCategoryDTO(p.Category),
		Seller:      sellerDTO{ID: p.Seller.ID, Email: p.Seller.Email},
		Images:      images,
		IsFavorite:  p.IsFavorite,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toPageDTO(p domain.ProductPage) productPageDTO {
	items := make([]productDTO, len(p.Items))
	for i, it := range p.Items {
		items[i] = toProductDTO(it)
	}
	return productPageDTO{
		Items:      items,
		Total:      p.Total,
		Page:       p.Page,
		PageSize:   p.PageSize,
		TotalPages: p.TotalPages(),
	}
}
