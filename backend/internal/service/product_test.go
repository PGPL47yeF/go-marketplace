package service_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"marketplace/internal/domain"
	"marketplace/internal/service"
	"marketplace/internal/service/mocks"
)

type productDeps struct {
	repo    *mocks.ProductRepository
	storage *mocks.ImageStorage
}

func newProductService(t *testing.T) (*service.ProductService, productDeps) {
	t.Helper()
	d := productDeps{repo: mocks.NewProductRepository(t), storage: mocks.NewImageStorage(t)}
	svc := service.NewProductService(d.repo, d.storage, service.ImageLimits{
		MaxSizeBytes:        1024,
		MaxImagesPerProduct: 3,
	}, nil)
	return svc, d
}

func validInput() domain.ProductInput {
	return domain.ProductInput{Title: "iPhone 15", Description: "Новый", PriceCents: 9_999_000, CategoryID: 1}
}

func ptr[T any](v T) *T { return &v }

func TestCreateProduct_Validation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*domain.ProductInput)
		field  string
	}{
		{"empty title", func(in *domain.ProductInput) { in.Title = "   " }, "title"},
		{"short title", func(in *domain.ProductInput) { in.Title = "ab" }, "title"},
		{"long title", func(in *domain.ProductInput) { in.Title = strings.Repeat("я", 201) }, "title"},
		{"long description", func(in *domain.ProductInput) { in.Description = strings.Repeat("a", 5001) }, "description"},
		{"zero price", func(in *domain.ProductInput) { in.PriceCents = 0 }, "price"},
		{"negative price", func(in *domain.ProductInput) { in.PriceCents = -100 }, "price"},
		{"huge price", func(in *domain.ProductInput) { in.PriceCents = 1 << 60 }, "price"},
		{"no category", func(in *domain.ProductInput) { in.CategoryID = 0 }, "category_id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, d := newProductService(t)
			d.repo.EXPECT().CategoryExists(mock.Anything, mock.Anything).Return(true, nil).Maybe()

			in := validInput()
			tc.mutate(&in)
			_, err := svc.Create(context.Background(), 1, in)

			var verr *domain.ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Contains(t, verr.Fields, tc.field)
			d.repo.AssertNotCalled(t, "CreateProduct", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestCreateProduct_UnknownCategory(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().CategoryExists(mock.Anything, int64(99)).Return(false, nil)

	in := validInput()
	in.CategoryID = 99
	_, err := svc.Create(context.Background(), 1, in)

	var verr *domain.ValidationError
	require.ErrorAs(t, err, &verr)
	assert.Equal(t, "категория не найдена", verr.Fields["category_id"])
}

func TestCreateProduct_Success(t *testing.T) {
	svc, d := newProductService(t)
	ctx := context.Background()

	d.repo.EXPECT().CategoryExists(mock.Anything, int64(1)).Return(true, nil)
	d.repo.EXPECT().CreateProduct(mock.Anything, int64(5), mock.MatchedBy(func(in domain.ProductInput) bool {
		return in.Title == "iPhone 15" // пробелы обрезаны
	})).Return(10, nil)
	d.repo.EXPECT().GetProduct(mock.Anything, int64(10)).Return(domain.Product{
		ID: 10, Title: "iPhone 15", Seller: domain.Seller{ID: 5},
		Images: []domain.Image{{ID: 1, ObjectKey: "products/10/a.png"}},
	}, nil)
	d.repo.EXPECT().FavoriteProductIDs(mock.Anything, int64(5), []int64{10}).Return(map[int64]bool{}, nil)
	d.storage.EXPECT().URL("products/10/a.png").Return("http://cdn/products/10/a.png")

	in := validInput()
	in.Title = "  iPhone 15  "
	p, err := svc.Create(ctx, 5, in)
	require.NoError(t, err)
	assert.Equal(t, int64(10), p.ID)
	assert.Equal(t, "http://cdn/products/10/a.png", p.Images[0].URL)
}

func TestUpdateProduct_ForbiddenForNonOwner(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(10)).Return(2, nil)

	_, err := svc.Update(context.Background(), 1, 10, validInput())
	assert.ErrorIs(t, err, domain.ErrForbidden)
	d.repo.AssertNotCalled(t, "UpdateProduct", mock.Anything, mock.Anything, mock.Anything)
}

func TestUpdateProduct_NotFound(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(10)).Return(0, domain.ErrNotFound)

	_, err := svc.Update(context.Background(), 1, 10, validInput())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestDeleteProduct_ForbiddenForNonOwner(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(10)).Return(2, nil)

	err := svc.Delete(context.Background(), 1, 10)
	assert.ErrorIs(t, err, domain.ErrForbidden)
	d.repo.AssertNotCalled(t, "DeleteProduct", mock.Anything, mock.Anything)
}

func TestDeleteProduct_RemovesImagesFromStorage(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(10)).Return(1, nil)
	d.repo.EXPECT().DeleteProduct(mock.Anything, int64(10)).Return([]string{"k1", "k2"}, nil)
	d.storage.EXPECT().Delete(mock.Anything, "k1").Return(nil)
	// Ошибка хранилища не должна откатывать удаление товара — она только логируется.
	d.storage.EXPECT().Delete(mock.Anything, "k2").Return(errors.New("minio unavailable"))

	require.NoError(t, svc.Delete(context.Background(), 1, 10))
}

func TestNormalizeFilter(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		f, err := service.NormalizeFilter(domain.ProductFilter{Query: "  phone "})
		require.NoError(t, err)
		assert.Equal(t, "phone", f.Query)
		assert.Equal(t, 1, f.Page)
		assert.Equal(t, service.DefaultPageSize, f.PageSize)
		assert.Equal(t, domain.SortNewest, f.Sort)
	})

	bad := []struct {
		name  string
		f     domain.ProductFilter
		field string
	}{
		{"page below 1", domain.ProductFilter{Page: -1}, "page"},
		{"page size too big", domain.ProductFilter{PageSize: service.MaxPageSize + 1}, "page_size"},
		{"page size negative", domain.ProductFilter{PageSize: -1}, "page_size"},
		{"min > max", domain.ProductFilter{MinPrice: ptr[int64](500), MaxPrice: ptr[int64](100)}, "max_price"},
		{"negative min", domain.ProductFilter{MinPrice: ptr[int64](-1)}, "min_price"},
		{"unknown sort", domain.ProductFilter{Sort: "random"}, "sort"},
		{"long query", domain.ProductFilter{Query: strings.Repeat("q", 101)}, "q"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.NormalizeFilter(tc.f)
			var verr *domain.ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Contains(t, verr.Fields, tc.field)
		})
	}
}

func TestSearch_PassesNormalizedFilterAndPaginates(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().SearchProducts(mock.Anything, mock.MatchedBy(func(f domain.ProductFilter) bool {
		return f.Query == "phone" && f.Page == 2 && f.PageSize == 5 && f.Sort == domain.SortPriceAsc &&
			*f.CategoryID == 3 && *f.MinPrice == 100 && *f.MaxPrice == 900
	})).Return([]domain.Product{{ID: 1}, {ID: 2}}, 12, nil)

	page, err := svc.Search(context.Background(), domain.ProductFilter{
		Query: "phone", Page: 2, PageSize: 5, Sort: domain.SortPriceAsc,
		CategoryID: ptr[int64](3), MinPrice: ptr[int64](100), MaxPrice: ptr[int64](900),
	}, nil)
	require.NoError(t, err)
	assert.Len(t, page.Items, 2)
	assert.Equal(t, int64(12), page.Total)
	assert.Equal(t, 3, page.TotalPages())
}

func TestSearch_MarksFavoritesForViewer(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().SearchProducts(mock.Anything, mock.Anything).Return([]domain.Product{{ID: 1}, {ID: 2}}, 2, nil)
	d.repo.EXPECT().FavoriteProductIDs(mock.Anything, int64(9), []int64{1, 2}).Return(map[int64]bool{2: true}, nil)

	page, err := svc.Search(context.Background(), domain.ProductFilter{}, ptr[int64](9))
	require.NoError(t, err)
	assert.False(t, page.Items[0].IsFavorite)
	assert.True(t, page.Items[1].IsFavorite)
}

var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

func TestAddImage_Success(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(7)).Return(1, nil)
	d.repo.EXPECT().CountProductImages(mock.Anything, int64(7)).Return(0, nil)
	d.storage.EXPECT().Put(mock.Anything, mock.MatchedBy(func(key string) bool {
		return strings.HasPrefix(key, "products/7/") && strings.HasSuffix(key, ".png")
	}), mock.Anything, int64(len(pngHeader)), "image/png").Return(nil)
	d.repo.EXPECT().CreateProductImage(mock.Anything, mock.MatchedBy(func(img domain.Image) bool {
		return img.ProductID == 7 && img.ContentType == "image/png"
	})).RunAndReturn(func(_ context.Context, img domain.Image) (domain.Image, error) {
		img.ID = 100
		return img, nil
	})
	d.storage.EXPECT().URL(mock.Anything).Return("http://cdn/x.png")

	img, err := svc.AddImage(context.Background(), 1, 7, bytes.NewReader(pngHeader))
	require.NoError(t, err)
	assert.Equal(t, int64(100), img.ID)
	assert.Equal(t, "http://cdn/x.png", img.URL)
}

func TestAddImage_Rejects(t *testing.T) {
	cases := []struct {
		name  string
		data  []byte
		count int64
	}{
		{"not an image", []byte("hello, this is plain text"), 0},
		{"too large", append(append([]byte{}, pngHeader...), make([]byte, 2048)...), 0},
		{"empty", nil, 0},
		{"too many images", pngHeader, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, d := newProductService(t)
			d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(7)).Return(1, nil)
			d.repo.EXPECT().CountProductImages(mock.Anything, int64(7)).Return(tc.count, nil)

			_, err := svc.AddImage(context.Background(), 1, 7, bytes.NewReader(tc.data))
			var verr *domain.ValidationError
			require.ErrorAs(t, err, &verr)
			assert.Contains(t, verr.Fields, "image")
			d.storage.AssertNotCalled(t, "Put", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestAddImage_ForbiddenForNonOwner(t *testing.T) {
	svc, d := newProductService(t)
	d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(7)).Return(2, nil)

	_, err := svc.AddImage(context.Background(), 1, 7, bytes.NewReader(pngHeader))
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestAddImage_CleansUpObjectWhenDBFails(t *testing.T) {
	svc, d := newProductService(t)
	var uploadedKey string
	d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(7)).Return(1, nil)
	d.repo.EXPECT().CountProductImages(mock.Anything, int64(7)).Return(0, nil)
	d.storage.EXPECT().Put(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		RunAndReturn(func(_ context.Context, key string, _ io.Reader, _ int64, _ string) error {
			uploadedKey = key
			return nil
		})
	d.repo.EXPECT().CreateProductImage(mock.Anything, mock.Anything).Return(domain.Image{}, errors.New("db down"))
	d.storage.EXPECT().Delete(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, key string) error {
		assert.Equal(t, uploadedKey, key)
		return nil
	})

	_, err := svc.AddImage(context.Background(), 1, 7, bytes.NewReader(pngHeader))
	require.Error(t, err)
}

func TestDeleteImage(t *testing.T) {
	t.Run("owner", func(t *testing.T) {
		svc, d := newProductService(t)
		d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(7)).Return(1, nil)
		d.repo.EXPECT().DeleteProductImage(mock.Anything, int64(7), int64(3)).Return("products/7/a.png", nil)
		d.storage.EXPECT().Delete(mock.Anything, "products/7/a.png").Return(nil)

		require.NoError(t, svc.DeleteImage(context.Background(), 1, 7, 3))
	})
	t.Run("not owner", func(t *testing.T) {
		svc, d := newProductService(t)
		d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(7)).Return(2, nil)

		assert.ErrorIs(t, svc.DeleteImage(context.Background(), 1, 7, 3), domain.ErrForbidden)
	})
	t.Run("image of another product", func(t *testing.T) {
		svc, d := newProductService(t)
		d.repo.EXPECT().GetProductSellerID(mock.Anything, int64(7)).Return(1, nil)
		d.repo.EXPECT().DeleteProductImage(mock.Anything, int64(7), int64(3)).Return("", domain.ErrNotFound)

		assert.ErrorIs(t, svc.DeleteImage(context.Background(), 1, 7, 3), domain.ErrNotFound)
	})
}
