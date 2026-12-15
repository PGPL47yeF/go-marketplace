package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"marketplace/internal/auth"
	"marketplace/internal/domain"
	"marketplace/internal/httpapi"
	"marketplace/internal/metrics"
	"marketplace/internal/service"
	"marketplace/internal/service/mocks"
)

type env struct {
	handler  http.Handler
	jwt      *auth.JWTManager
	users    *mocks.UserRepository
	products *mocks.ProductRepository
	storage  *mocks.ImageStorage
}

func newEnv(t *testing.T) *env {
	t.Helper()
	e := &env{
		jwt:      auth.NewJWTManager(strings.Repeat("s", 32), time.Minute),
		users:    mocks.NewUserRepository(t),
		products: mocks.NewProductRepository(t),
		storage:  mocks.NewImageStorage(t),
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	e.handler = httpapi.NewRouter(httpapi.Deps{
		Auth:     service.NewAuthService(e.users, e.jwt, time.Hour),
		Products: service.NewProductService(e.products, e.storage, service.ImageLimits{MaxSizeBytes: 1024, MaxImagesPerProduct: 5}, logger),
		Metrics:  metrics.New(),
		Logger:   logger,
	})
	return e
}

func (e *env) token(t *testing.T, userID int64) string {
	t.Helper()
	tok, err := e.jwt.Issue(userID)
	require.NoError(t, err)
	return tok
}

func (e *env) do(t *testing.T, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

type errResp struct {
	Error struct {
		Code   string            `json:"code"`
		Fields map[string]string `json:"fields"`
	} `json:"error"`
}

func decodeErr(t *testing.T, rec *httptest.ResponseRecorder) errResp {
	t.Helper()
	var e errResp
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &e), rec.Body.String())
	return e
}

func TestCreateProduct_RequiresAuth(t *testing.T) {
	e := newEnv(t)
	body := map[string]any{"title": "Phone", "price": 10, "category_id": 1}

	rec := e.do(t, http.MethodPost, "/api/products", "", body)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, "unauthorized", decodeErr(t, rec).Error.Code)

	rec = e.do(t, http.MethodPost, "/api/products", "invalid.token.value", body)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestProtectedRoutes_RequireAuth(t *testing.T) {
	e := newEnv(t)
	routes := []struct{ method, path string }{
		{http.MethodGet, "/api/me"},
		{http.MethodGet, "/api/me/products"},
		{http.MethodPut, "/api/products/1"},
		{http.MethodDelete, "/api/products/1"},
		{http.MethodPost, "/api/products/1/images"},
		{http.MethodDelete, "/api/products/1/images/1"},
		{http.MethodPut, "/api/products/1/favorite"},
	}
	for _, r := range routes {
		rec := e.do(t, r.method, r.path, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, "%s %s", r.method, r.path)
	}
}

func TestCreateProduct_ValidationErrors(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/products", e.token(t, 1), map[string]any{
		"title": "ab", "price": -5, "category_id": 0,
	})
	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	er := decodeErr(t, rec)
	assert.Equal(t, "validation_error", er.Error.Code)
	assert.Contains(t, er.Error.Fields, "title")
	assert.Contains(t, er.Error.Fields, "price")
	assert.Contains(t, er.Error.Fields, "category_id")
}

func TestCreateProduct_RejectsMalformedJSON(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/products", e.token(t, 1), map[string]any{"unknown": 1})
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCreateProduct_Success(t *testing.T) {
	e := newEnv(t)
	e.products.EXPECT().CategoryExists(mock.Anything, int64(2)).Return(true, nil)
	e.products.EXPECT().CreateProduct(mock.Anything, int64(1), domain.ProductInput{
		Title: "Велосипед", Description: "", PriceCents: 1_250_050, CategoryID: 2,
	}).Return(42, nil)
	e.products.EXPECT().GetProduct(mock.Anything, int64(42)).Return(domain.Product{
		ID: 42, Title: "Велосипед", PriceCents: 1_250_050, Seller: domain.Seller{ID: 1},
	}, nil)
	e.products.EXPECT().FavoriteProductIDs(mock.Anything, int64(1), []int64{42}).Return(nil, nil)

	rec := e.do(t, http.MethodPost, "/api/products", e.token(t, 1), map[string]any{
		"title": "Велосипед", "price": 12500.50, "category_id": 2,
	})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	assert.Equal(t, "/api/products/42", rec.Header().Get("Location"))

	var p struct {
		ID         int64   `json:"id"`
		Price      float64 `json:"price"`
		PriceCents int64   `json:"price_cents"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &p))
	assert.Equal(t, int64(42), p.ID)
	assert.Equal(t, 12500.50, p.Price)
}

func TestUpdateProduct_ForeignProductForbidden(t *testing.T) {
	e := newEnv(t)
	e.products.EXPECT().GetProductSellerID(mock.Anything, int64(10)).Return(2, nil)

	rec := e.do(t, http.MethodPut, "/api/products/10", e.token(t, 1), map[string]any{
		"title": "Чужой товар", "price": 100, "category_id": 1,
	})
	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestDeleteProduct_ForeignProductForbidden(t *testing.T) {
	e := newEnv(t)
	e.products.EXPECT().GetProductSellerID(mock.Anything, int64(10)).Return(2, nil)

	rec := e.do(t, http.MethodDelete, "/api/products/10", e.token(t, 1), nil)
	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestGetProduct_NotFound(t *testing.T) {
	e := newEnv(t)
	e.products.EXPECT().GetProduct(mock.Anything, int64(404)).Return(domain.Product{}, domain.ErrNotFound)

	assert.Equal(t, http.StatusNotFound, e.do(t, http.MethodGet, "/api/products/404", "", nil).Code)
	assert.Equal(t, http.StatusNotFound, e.do(t, http.MethodGet, "/api/products/abc", "", nil).Code)
}

func TestListProducts_ParsesFiltersAndPagination(t *testing.T) {
	e := newEnv(t)
	e.products.EXPECT().SearchProducts(mock.Anything, mock.MatchedBy(func(f domain.ProductFilter) bool {
		return f.Query == "iPhone" &&
			f.CategoryID != nil && *f.CategoryID == 1 &&
			f.MinPrice != nil && *f.MinPrice == 1000 &&
			f.MaxPrice != nil && *f.MaxPrice == 99_999 &&
			f.Sort == domain.SortPriceDesc &&
			f.Page == 2 && f.PageSize == 5 &&
			f.SellerID == nil
	})).Return([]domain.Product{{ID: 1}, {ID: 2}}, 7, nil)

	rec := e.do(t, http.MethodGet,
		"/api/products?q=iPhone&category_id=1&min_price=10&max_price=999.99&sort=price_desc&page=2&page_size=5", "", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var page struct {
		Items      []json.RawMessage `json:"items"`
		Total      int64             `json:"total"`
		Page       int               `json:"page"`
		PageSize   int               `json:"page_size"`
		TotalPages int               `json:"total_pages"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &page))
	assert.Len(t, page.Items, 2)
	assert.Equal(t, int64(7), page.Total)
	assert.Equal(t, 2, page.Page)
	assert.Equal(t, 5, page.PageSize)
	assert.Equal(t, 2, page.TotalPages)
}

func TestListProducts_InvalidParams(t *testing.T) {
	e := newEnv(t)
	for _, q := range []string{
		"page=0", "page=-1", "page=abc", "page_size=0", "page_size=1000",
		"min_price=abc", "min_price=500&max_price=100", "category_id=x", "sort=random",
	} {
		rec := e.do(t, http.MethodGet, "/api/products?"+q, "", nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, q)
	}
}

func TestMyProducts_ScopedToCurrentUser(t *testing.T) {
	e := newEnv(t)
	e.products.EXPECT().SearchProducts(mock.Anything, mock.MatchedBy(func(f domain.ProductFilter) bool {
		return f.SellerID != nil && *f.SellerID == 5
	})).Return([]domain.Product{}, 0, nil)

	rec := e.do(t, http.MethodGet, "/api/me/products", e.token(t, 5), nil)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	e := newEnv(t)
	e.users.EXPECT().GetUserByEmail(mock.Anything, "a@example.com").Return(domain.User{}, domain.ErrNotFound)

	rec := e.do(t, http.MethodPost, "/api/auth/login", "", map[string]string{"email": "a@example.com", "password": "password123"})
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, "invalid_credentials", decodeErr(t, rec).Error.Code)
}

func TestRegister_Conflict(t *testing.T) {
	e := newEnv(t)
	e.users.EXPECT().CreateUser(mock.Anything, "a@example.com", mock.Anything).Return(domain.User{}, domain.ErrConflict)

	rec := e.do(t, http.MethodPost, "/api/auth/register", "", map[string]string{"email": "a@example.com", "password": "password123"})
	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Contains(t, decodeErr(t, rec).Error.Fields, "email")
}

func TestUploadImage_RejectsWrongFormat(t *testing.T) {
	e := newEnv(t)
	e.products.EXPECT().GetProductSellerID(mock.Anything, int64(3)).Return(1, nil)
	e.products.EXPECT().CountProductImages(mock.Anything, int64(3)).Return(0, nil)

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("image", "evil.png") // расширение не важно — проверяется содержимое
	require.NoError(t, err)
	_, _ = fw.Write([]byte("#!/bin/sh\necho pwned"))
	require.NoError(t, mw.Close())

	req := httptest.NewRequest(http.MethodPost, "/api/products/3/images", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+e.token(t, 1))
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
}

func TestHealthAndMetrics(t *testing.T) {
	e := newEnv(t)
	assert.Equal(t, http.StatusOK, e.do(t, http.MethodGet, "/healthz", "", nil).Code)

	_ = e.do(t, http.MethodGet, "/api/products/abc", "", nil)
	rec := e.do(t, http.MethodGet, "/metrics", "", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `http_requests_total{method="GET",route="/api/products/{id}",status="404"}`)
}
