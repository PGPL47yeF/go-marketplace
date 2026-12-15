//go:build integration

package integration

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	catElectronics = 1
	catBooks       = 4
)

func TestAuth_RegisterLoginAndMe(t *testing.T) {
	u := register(t)

	// Повторная регистрация с тем же email (в другом регистре) — конфликт.
	status := call(t, http.MethodPost, "/api/auth/register", "",
		map[string]string{"email": strings.ToUpper(u.Email), "password": "password123"}, nil)
	assert.Equal(t, http.StatusConflict, status)

	var login struct {
		AccessToken string `json:"access_token"`
	}
	status = call(t, http.MethodPost, "/api/auth/login", "",
		map[string]string{"email": u.Email, "password": "password123"}, &login)
	require.Equal(t, http.StatusOK, status)
	require.NotEmpty(t, login.AccessToken)

	var me struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
	}
	require.Equal(t, http.StatusOK, call(t, http.MethodGet, "/api/me", login.AccessToken, nil, &me))
	assert.Equal(t, u.ID, me.ID)
	assert.Equal(t, u.Email, me.Email)

	assert.Equal(t, http.StatusUnauthorized, call(t, http.MethodGet, "/api/me", "", nil, nil))
}

func TestAuth_InvalidCredentials(t *testing.T) {
	u := register(t)
	cases := []map[string]string{
		{"email": u.Email, "password": "wrong-password"},
		{"email": "nobody@example.com", "password": "password123"},
		{"email": "", "password": ""},
	}
	for _, body := range cases {
		assert.Equal(t, http.StatusUnauthorized, call(t, http.MethodPost, "/api/auth/login", "", body, nil), body)
	}
	assert.Equal(t, http.StatusUnprocessableEntity, call(t, http.MethodPost, "/api/auth/register", "",
		map[string]string{"email": "bad-email", "password": "123"}, nil))
}

func TestAuth_RefreshTokenRotation(t *testing.T) {
	u := register(t)
	var tokens struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	require.Equal(t, http.StatusOK, call(t, http.MethodPost, "/api/auth/refresh", "",
		map[string]string{"refresh_token": u.RefreshToken}, &tokens))
	assert.NotEqual(t, u.RefreshToken, tokens.RefreshToken)

	// Старый refresh-токен одноразовый.
	assert.Equal(t, http.StatusUnauthorized, call(t, http.MethodPost, "/api/auth/refresh", "",
		map[string]string{"refresh_token": u.RefreshToken}, nil))

	// После logout новый токен тоже не работает.
	require.Equal(t, http.StatusNoContent, call(t, http.MethodPost, "/api/auth/logout", "",
		map[string]string{"refresh_token": tokens.RefreshToken}, nil))
	assert.Equal(t, http.StatusUnauthorized, call(t, http.MethodPost, "/api/auth/refresh", "",
		map[string]string{"refresh_token": tokens.RefreshToken}, nil))
}

func TestProducts_Permissions(t *testing.T) {
	alice, bob := register(t), register(t)
	body := map[string]any{"title": "Ноутбук", "price": 50000, "category_id": catElectronics}

	assert.Equal(t, http.StatusUnauthorized, call(t, http.MethodPost, "/api/products", "", body, nil))

	p := createProduct(t, alice, "Ноутбук", 50000, catElectronics)
	assert.Equal(t, alice.ID, p.Seller.ID)

	update := map[string]any{"title": "Ноутбук б/у", "price": 40000, "category_id": catElectronics}
	assert.Equal(t, http.StatusForbidden, call(t, http.MethodPut, "/api/products/"+itoa(p.ID), bob.AccessToken, update, nil))
	assert.Equal(t, http.StatusForbidden, call(t, http.MethodDelete, "/api/products/"+itoa(p.ID), bob.AccessToken, nil, nil))

	var updated product
	require.Equal(t, http.StatusOK, call(t, http.MethodPut, "/api/products/"+itoa(p.ID), alice.AccessToken, update, &updated))
	assert.Equal(t, "Ноутбук б/у", updated.Title)
	assert.Equal(t, int64(4_000_000), updated.PriceCents)

	// Просматривать может любой, включая анонимов.
	var got product
	require.Equal(t, http.StatusOK, call(t, http.MethodGet, "/api/products/"+itoa(p.ID), "", nil, &got))
	assert.Equal(t, "Ноутбук б/у", got.Title)

	require.Equal(t, http.StatusNoContent, call(t, http.MethodDelete, "/api/products/"+itoa(p.ID), alice.AccessToken, nil, nil))
	assert.Equal(t, http.StatusNotFound, call(t, http.MethodGet, "/api/products/"+itoa(p.ID), "", nil, nil))
}

func TestProducts_Validation(t *testing.T) {
	u := register(t)
	cases := []map[string]any{
		{"title": "", "price": 100, "category_id": catElectronics},
		{"title": "ok title", "price": 0, "category_id": catElectronics},
		{"title": "ok title", "price": -1, "category_id": catElectronics},
		{"title": "ok title", "price": 100, "category_id": 9999},
		{"title": strings.Repeat("x", 201), "price": 100, "category_id": catElectronics},
	}
	for _, body := range cases {
		assert.Equal(t, http.StatusUnprocessableEntity, call(t, http.MethodPost, "/api/products", u.AccessToken, body, nil), body)
	}
}

func TestSearch_AndFilters(t *testing.T) {
	u := register(t)
	tag := uniq("tag")
	createProduct(t, u, tag+" iPhone 15 Pro", 99990, catElectronics)
	createProduct(t, u, tag+" чехол для IPHONE", 990, catElectronics)
	createProduct(t, u, tag+" Samsung Galaxy", 59990, catElectronics)
	createProduct(t, u, tag+" Книга про iphone", 1500, catBooks)
	createProduct(t, u, tag+" 100% хлопок", 2000, catBooks)

	search := func(params url.Values) page {
		t.Helper()
		var p page
		require.Equal(t, http.StatusOK, call(t, http.MethodGet, "/api/products?"+params.Encode(), "", nil, &p))
		return p
	}
	titles := func(p page) []string {
		out := make([]string, len(p.Items))
		for i, it := range p.Items {
			out[i] = strings.TrimPrefix(it.Title, tag+" ")
		}
		return out
	}

	// Поиск по тегу в любом регистре находит все товары.
	assert.Equal(t, int64(5), search(url.Values{"q": {strings.ToUpper(tag)}}).Total)

	// Поиск по части слова (середина тега).
	assert.Equal(t, int64(5), search(url.Values{"q": {strings.ToUpper(tag[2:7])}}).Total)

	// Частичное совпадение без учёта регистра: «iPhone», «IPHONE», «iphone».
	var mine page
	require.Equal(t, http.StatusOK, call(t, http.MethodGet,
		"/api/me/products?q=iPhOnE&sort=price_asc", u.AccessToken, nil, &mine))
	assert.Equal(t, []string{"чехол для IPHONE", "Книга про iphone", "iPhone 15 Pro"}, titles(mine))

	// Поиск + фильтр по категории.
	p := search(url.Values{"q": {tag}, "category_id": {itoa(catBooks)}, "sort": {"price_asc"}})
	assert.Equal(t, []string{"Книга про iphone", "100% хлопок"}, titles(p))

	// Поиск + диапазон цен + сортировка.
	p = search(url.Values{"q": {tag}, "min_price": {"1000"}, "max_price": {"60000"}, "sort": {"price_desc"}})
	assert.Equal(t, []string{"Samsung Galaxy", "100% хлопок", "Книга про iphone"}, titles(p))

	// Комбинация всего: подстрока «phone» в категории «Электроника» дешевле 50 000 ₽.
	require.Equal(t, http.StatusOK, call(t, http.MethodGet,
		"/api/me/products?q=PHONE&category_id=1&max_price=50000", u.AccessToken, nil, &mine))
	assert.Equal(t, []string{"чехол для IPHONE"}, titles(mine))

	// «%» в запросе ищется буквально, а не как шаблон LIKE.
	p = search(url.Values{"q": {tag + " 100%"}})
	assert.Equal(t, []string{"100% хлопок"}, titles(p))
	assert.Equal(t, int64(0), search(url.Values{"q": {tag + "%"}}).Total)
}

func TestPagination(t *testing.T) {
	u := register(t)
	tag := uniq("page")
	for i := 0; i < 7; i++ {
		createProduct(t, u, tag+" товар "+itoa(int64(i)), float64(100+i), catBooks)
	}

	seen := map[int64]bool{}
	for pageNum, wantLen := range map[int]int{1: 3, 2: 3, 3: 1, 4: 0} {
		var p page
		require.Equal(t, http.StatusOK, call(t, http.MethodGet,
			"/api/products?q="+tag+"&page_size=3&page="+itoa(int64(pageNum)), "", nil, &p))
		assert.Equal(t, int64(7), p.Total, "page %d", pageNum)
		assert.Equal(t, 3, p.TotalPages)
		assert.Equal(t, pageNum, p.Page)
		assert.Len(t, p.Items, wantLen, "page %d", pageNum)
		for _, it := range p.Items {
			assert.False(t, seen[it.ID], "товар %d встретился на двух страницах", it.ID)
			seen[it.ID] = true
		}
	}
	assert.Len(t, seen, 7)

	assert.Equal(t, http.StatusUnprocessableEntity, call(t, http.MethodGet, "/api/products?page=0", "", nil, nil))
	assert.Equal(t, http.StatusUnprocessableEntity, call(t, http.MethodGet, "/api/products?page_size=101", "", nil, nil))
}

func TestImages_UploadViewDelete(t *testing.T) {
	alice, bob := register(t), register(t)
	p := createProduct(t, alice, uniq("photo")+" камера", 25000, catElectronics)

	status, img := uploadImage(t, alice.AccessToken, p.ID, tinyPNG)
	require.Equal(t, http.StatusCreated, status)
	require.NotEmpty(t, img.URL)

	// Изображение видно в карточке товара и доступно по ссылке напрямую из MinIO.
	var got product
	require.Equal(t, http.StatusOK, call(t, http.MethodGet, "/api/products/"+itoa(p.ID), "", nil, &got))
	require.Len(t, got.Images, 1)
	assert.Equal(t, img.URL, got.Images[0].URL)

	resp, err := http.Get(img.URL)
	require.NoError(t, err)
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "image/png", resp.Header.Get("Content-Type"))
	assert.True(t, bytes.Equal(tinyPNG, data))

	// Ограничения: формат, размер, владелец.
	status, _ = uploadImage(t, alice.AccessToken, p.ID, []byte("<html>not an image</html>"))
	assert.Equal(t, http.StatusUnprocessableEntity, status)
	big := append(append([]byte{}, tinyPNG...), make([]byte, maxImageBytes)...)
	status, _ = uploadImage(t, alice.AccessToken, p.ID, big)
	assert.Contains(t, []int{http.StatusUnprocessableEntity, http.StatusRequestEntityTooLarge}, status)
	status, _ = uploadImage(t, bob.AccessToken, p.ID, tinyPNG)
	assert.Equal(t, http.StatusForbidden, status)

	// Удаление изображения удаляет и объект в MinIO.
	key := keyFromURL(img.URL)
	assert.Equal(t, http.StatusForbidden, call(t, http.MethodDelete,
		"/api/products/"+itoa(p.ID)+"/images/"+itoa(img.ID), bob.AccessToken, nil, nil))
	require.Equal(t, http.StatusNoContent, call(t, http.MethodDelete,
		"/api/products/"+itoa(p.ID)+"/images/"+itoa(img.ID), alice.AccessToken, nil, nil))
	exists, err := objects.Exists(context.Background(), key)
	require.NoError(t, err)
	assert.False(t, exists)

	// Лимит количества изображений (3 в тестовой конфигурации).
	var keys []string
	for i := 0; i < 3; i++ {
		status, img := uploadImage(t, alice.AccessToken, p.ID, tinyPNG)
		require.Equal(t, http.StatusCreated, status)
		keys = append(keys, keyFromURL(img.URL))
	}
	status, _ = uploadImage(t, alice.AccessToken, p.ID, tinyPNG)
	assert.Equal(t, http.StatusUnprocessableEntity, status)

	// Удаление товара удаляет все его файлы из MinIO.
	require.Equal(t, http.StatusNoContent, call(t, http.MethodDelete, "/api/products/"+itoa(p.ID), alice.AccessToken, nil, nil))
	for _, k := range keys {
		exists, err := objects.Exists(context.Background(), k)
		require.NoError(t, err)
		assert.False(t, exists, k)
	}
}

func TestFavorites(t *testing.T) {
	seller, buyer := register(t), register(t)
	p := createProduct(t, seller, uniq("fav")+" гитара", 15000, catElectronics)

	require.Equal(t, http.StatusNoContent, call(t, http.MethodPut, "/api/products/"+itoa(p.ID)+"/favorite", buyer.AccessToken, nil, nil))
	// Повторное добавление идемпотентно.
	require.Equal(t, http.StatusNoContent, call(t, http.MethodPut, "/api/products/"+itoa(p.ID)+"/favorite", buyer.AccessToken, nil, nil))

	var favs page
	require.Equal(t, http.StatusOK, call(t, http.MethodGet, "/api/me/favorites", buyer.AccessToken, nil, &favs))
	require.Equal(t, int64(1), favs.Total)
	assert.True(t, favs.Items[0].IsFavorite)

	assert.Equal(t, http.StatusNotFound, call(t, http.MethodPut, "/api/products/999999999/favorite", buyer.AccessToken, nil, nil))

	require.Equal(t, http.StatusNoContent, call(t, http.MethodDelete, "/api/products/"+itoa(p.ID)+"/favorite", buyer.AccessToken, nil, nil))
	require.Equal(t, http.StatusOK, call(t, http.MethodGet, "/api/me/favorites", buyer.AccessToken, nil, &favs))
	assert.Equal(t, int64(0), favs.Total)
}

func keyFromURL(u string) string {
	_, key, _ := strings.Cut(u, "/test-images/")
	return key
}
