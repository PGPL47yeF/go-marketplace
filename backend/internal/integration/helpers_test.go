//go:build integration

package integration

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type user struct {
	ID           int64
	Email        string
	AccessToken  string
	RefreshToken string
}

type product struct {
	ID         int64   `json:"id"`
	Title      string  `json:"title"`
	Price      float64 `json:"price"`
	PriceCents int64   `json:"price_cents"`
	IsFavorite bool    `json:"is_favorite"`
	Category   struct {
		ID int64 `json:"id"`
	} `json:"category"`
	Seller struct {
		ID int64 `json:"id"`
	} `json:"seller"`
	Images []image `json:"images"`
}

type image struct {
	ID  int64  `json:"id"`
	URL string `json:"url"`
}

type page struct {
	Items      []product `json:"items"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	PageSize   int       `json:"page_size"`
	TotalPages int       `json:"total_pages"`
}

func uniq(prefix string) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

// call выполняет запрос и при необходимости декодирует JSON-ответ в out.
func call(t *testing.T, method, path, token string, body any, out any) int {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, server.URL+path, r)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	if out != nil && resp.StatusCode < 300 && len(data) > 0 {
		require.NoError(t, json.Unmarshal(data, out), string(data))
	}
	return resp.StatusCode
}

func register(t *testing.T) user {
	t.Helper()
	email := uniq("user") + "@example.com"
	var resp struct {
		User struct {
			ID int64 `json:"id"`
		} `json:"user"`
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	status := call(t, http.MethodPost, "/api/auth/register", "",
		map[string]string{"email": email, "password": "password123"}, &resp)
	require.Equal(t, http.StatusCreated, status)
	return user{ID: resp.User.ID, Email: email, AccessToken: resp.AccessToken, RefreshToken: resp.RefreshToken}
}

func createProduct(t *testing.T, u user, title string, price float64, categoryID int64) product {
	t.Helper()
	var p product
	status := call(t, http.MethodPost, "/api/products", u.AccessToken, map[string]any{
		"title": title, "description": "описание", "price": price, "category_id": categoryID,
	}, &p)
	require.Equal(t, http.StatusCreated, status)
	return p
}

func uploadImage(t *testing.T, token string, productID int64, data []byte) (int, image) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("image", "photo")
	require.NoError(t, err)
	_, err = fw.Write(data)
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req, err := http.NewRequest(http.MethodPost, server.URL+"/api/products/"+itoa(productID)+"/images", &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var img image
	if resp.StatusCode == http.StatusCreated {
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&img))
	}
	return resp.StatusCode, img
}

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// tinyPNG — валидный PNG 1x1.
var tinyPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0xf8, 0xcf, 0xc0, 0xf0,
	0x1f, 0x00, 0x05, 0x00, 0x01, 0xff, 0x89, 0x99, 0x3d, 0x1d, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45,
	0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}
