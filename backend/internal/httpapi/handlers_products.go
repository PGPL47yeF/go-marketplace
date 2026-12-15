package httpapi

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"

	"github.com/go-chi/chi/v5"

	"marketplace/internal/domain"
)

func (h *handler) listCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.products.Categories(r.Context())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	out := make([]categoryDTO, len(cats))
	for i, c := range cats {
		out[i] = toCategoryDTO(c)
	}
	writeJSON(w, http.StatusOK, out)
}

// parseFilter разбирает query-параметры каталога. Ошибки формата собираются в ValidationError.
func parseFilter(q url.Values) (domain.ProductFilter, error) {
	verr := domain.NewValidationError()
	f := domain.ProductFilter{Query: q.Get("q"), Sort: q.Get("sort")}

	parseInt := func(name string) int {
		v := q.Get(name)
		if v == "" {
			return 0
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			verr.Add(name, "ожидается целое число")
			return 0
		}
		if n == 0 {
			// 0 явно передан — это ошибка, а не «значение по умолчанию».
			return -1
		}
		return n
	}
	f.Page = parseInt("page")
	f.PageSize = parseInt("page_size")

	if v := q.Get("category_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			verr.Add("category_id", "ожидается положительное целое число")
		} else {
			f.CategoryID = &id
		}
	}
	parsePrice := func(name string) *int64 {
		v := q.Get(name)
		if v == "" {
			return nil
		}
		rub, err := strconv.ParseFloat(v, 64)
		if err != nil {
			verr.Add(name, "ожидается число")
			return nil
		}
		cents := rublesToCents(rub)
		return &cents
	}
	f.MinPrice = parsePrice("min_price")
	f.MaxPrice = parsePrice("max_price")

	return f, verr.OrNil()
}

func (h *handler) search(w http.ResponseWriter, r *http.Request, mutate func(*domain.ProductFilter)) {
	f, err := parseFilter(r.URL.Query())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if mutate != nil {
		mutate(&f)
	}
	page, err := h.products.Search(r.Context(), f, viewerID(r.Context()))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toPageDTO(page))
}

// GET /api/products?q=&category_id=&min_price=&max_price=&sort=&page=&page_size=
func (h *handler) listProducts(w http.ResponseWriter, r *http.Request) {
	h.search(w, r, nil)
}

func (h *handler) myProducts(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	h.search(w, r, func(f *domain.ProductFilter) { f.SellerID = &userID })
}

func (h *handler) myFavorites(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	h.search(w, r, func(f *domain.ProductFilter) { f.FavoriteOf = &userID })
}

func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.ErrNotFound
	}
	return id, nil
}

func (h *handler) getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	p, err := h.products.Get(r.Context(), id, viewerID(r.Context()))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProductDTO(p))
}

func (h *handler) createProduct(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	var req productRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	p, err := h.products.Create(r.Context(), userID, req.toInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.metrics.ProductsCreated.Inc()
	w.Header().Set("Location", "/api/products/"+strconv.FormatInt(p.ID, 10))
	writeJSON(w, http.StatusCreated, toProductDTO(p))
}

func (h *handler) updateProduct(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	var req productRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, r, err)
		return
	}
	p, err := h.products.Update(r.Context(), userID, id, req.toInput())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProductDTO(p))
}

func (h *handler) deleteProduct(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	id, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.products.Delete(r.Context(), userID, id); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/products/{id}/images — multipart/form-data, поле "image".
// Файл читается потоком (без временных файлов на диске), общий размер тела ограничен.
func (h *handler) uploadImage(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	productID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, h.maxImageBytes+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		h.writeError(w, r, badRequest("ожидается multipart/form-data"))
		return
	}
	part, err := findPart(mr, "image")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	defer part.Close()

	img, err := h.products.AddImage(r.Context(), userID, productID, part)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.metrics.ImagesUploaded.Inc()
	h.metrics.ImageBytes.Add(float64(img.SizeBytes))
	writeJSON(w, http.StatusCreated, toImageDTO(img))
}

func findPart(mr *multipart.Reader, name string) (*multipart.Part, error) {
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			verr := domain.NewValidationError()
			verr.Add(name, "файл не передан")
			return nil, verr
		}
		if err != nil {
			var maxBytes *http.MaxBytesError
			if errors.As(err, &maxBytes) {
				return nil, err
			}
			return nil, badRequest("некорректный multipart: %v", err)
		}
		if part.FormName() == name {
			return part, nil
		}
		_ = part.Close()
	}
}

func (h *handler) deleteImage(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	productID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	imageID, err := pathID(r, "imageID")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.products.DeleteImage(r.Context(), userID, productID, imageID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) addFavorite(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	productID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.products.AddFavorite(r.Context(), userID, productID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) removeFavorite(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFrom(r.Context())
	productID, err := pathID(r, "id")
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.products.RemoveFavorite(r.Context(), userID, productID); err != nil {
		h.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
