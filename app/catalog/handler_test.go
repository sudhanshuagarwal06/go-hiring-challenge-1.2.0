package catalog

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

type fakeProductsRepo struct {
	products    []models.Product
	total       int64
	product     models.Product
	err         error
	detailsErr  error
	offset      int
	limit       int
	filters     models.ProductFilters
	detailsCode string
}

func (f *fakeProductsRepo) GetAllProducts(offset, limit int, filters models.ProductFilters) ([]models.Product, int64, error) {
	f.offset = offset
	f.limit = limit
	f.filters = filters
	return f.products, f.total, f.err
}

func (f *fakeProductsRepo) GetProductByCode(code string) (models.Product, error) {
	f.detailsCode = code
	return f.product, f.detailsErr
}

func TestCatalogHandleGet(t *testing.T) {
	price := decimal.NewFromFloat(10.99)
	product := models.Product{Code: "PROD001", Price: price, Category: models.Category{Code: "CLOTHING", Name: "Clothing"}}

	t.Run("returns products with category and total", func(t *testing.T) {
		repo := &fakeProductsRepo{products: []models.Product{product}, total: 1}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, 0, repo.offset)
		assert.Equal(t, 10, repo.limit)
		assert.JSONEq(t, `{"total":1,"products":[{"code":"PROD001","price":10.99,"category":{"code":"CLOTHING","name":"Clothing"}}]}`, rec.Body.String())
	})

	t.Run("passes pagination", func(t *testing.T) {
		repo := &fakeProductsRepo{}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=10&limit=5", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, 10, repo.offset)
		assert.Equal(t, 5, repo.limit)
	})

	t.Run("clamps limit", func(t *testing.T) {
		repo := &fakeProductsRepo{}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=200", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, 100, repo.limit)
	})

	t.Run("passes category filter", func(t *testing.T) {
		repo := &fakeProductsRepo{}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog?category=CLOTHING", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, "CLOTHING", repo.filters.CategoryCode)
	})

	t.Run("passes price filter", func(t *testing.T) {
		repo := &fakeProductsRepo{}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog?price_lt=100", nil)
		handler.HandleGet(rec, req)

		assert.NotNil(t, repo.filters.PriceLessThan)
		assert.True(t, repo.filters.PriceLessThan.Equal(decimal.NewFromInt(100)))
	})

	t.Run("passes combined filters", func(t *testing.T) {
		repo := &fakeProductsRepo{}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog?category=CLOTHING&price_lt=50", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, "CLOTHING", repo.filters.CategoryCode)
		assert.True(t, repo.filters.PriceLessThan.Equal(decimal.NewFromInt(50)))
	})

	t.Run("invalid price filter returns bad request", func(t *testing.T) {
		repo := &fakeProductsRepo{}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog?price_lt=abc", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("repository error returns server error", func(t *testing.T) {
		repo := &fakeProductsRepo{err: errors.New("db failed")}
		handler := NewCatalogHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestCatalogHandleGetDetails(t *testing.T) {
	productPrice := decimal.NewFromFloat(20)
	variantPrice := decimal.NewFromFloat(21)
	product := models.Product{
		Code: "PROD001", Price: productPrice,
		Category: models.Category{Code: "CLOTHING", Name: "Clothing"},
		Variants: []models.Variant{
			{SKU: "SKU1", Name: "Variant A", Price: &variantPrice},
			{SKU: "SKU2", Name: "Variant B", Price: nil},
		},
	}

	t.Run("returns product details and inherits variant price", func(t *testing.T) {
		repo := &fakeProductsRepo{product: product}
		handler := NewCatalogHandler(repo)
		mux := http.NewServeMux()
		mux.HandleFunc("GET /catalog/{code}", handler.HandleGetDetails)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		mux.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "PROD001", repo.detailsCode)
		assert.JSONEq(t, `{"code":"PROD001","price":20,"category":{"code":"CLOTHING","name":"Clothing"},"variants":[{"sku":"SKU1","name":"Variant A","price":21},{"sku":"SKU2","name":"Variant B","price":20}]}`, rec.Body.String())
	})

	t.Run("not found", func(t *testing.T) {
		repo := &fakeProductsRepo{detailsErr: gorm.ErrRecordNotFound}
		handler := NewCatalogHandler(repo)
		mux := http.NewServeMux()
		mux.HandleFunc("GET /catalog/{code}", handler.HandleGetDetails)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/catalog/UNKNOWN", nil)
		mux.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
