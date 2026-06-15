package categories

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
)

type fakeCategoriesRepo struct {
	categories []models.Category
	created    models.Category
	err        error
	input      models.Category
}

func (f *fakeCategoriesRepo) GetAllCategories() ([]models.Category, error) {
	return f.categories, f.err
}

func (f *fakeCategoriesRepo) CreateCategory(category models.Category) (models.Category, error) {
	f.input = category
	if f.err != nil {
		return models.Category{}, f.err
	}
	return f.created, nil
}

func TestHandleGetCategories(t *testing.T) {
	t.Run("returns categories", func(t *testing.T) {
		repo := &fakeCategoriesRepo{categories: []models.Category{{Code: "CLOTHING", Name: "Clothing"}, {Code: "SHOES", Name: "Shoes"}}}
		handler := NewHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `[{"code":"CLOTHING","name":"Clothing"},{"code":"SHOES","name":"Shoes"}]`, rec.Body.String())
	})

	t.Run("returns empty list", func(t *testing.T) {
		repo := &fakeCategoriesRepo{categories: []models.Category{}}
		handler := NewHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		handler.HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `[]`, rec.Body.String())
	})
}

func TestHandlePostCategory(t *testing.T) {
	t.Run("successful create", func(t *testing.T) {
		repo := &fakeCategoriesRepo{created: models.Category{ID: 4, Code: "WATCHES", Name: "Watches"}}
		handler := NewHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`{"code":"WATCHES","name":"Watches"}`))
		handler.HandlePost(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "WATCHES", repo.input.Code)
		assert.JSONEq(t, `{"id":4,"code":"WATCHES","name":"Watches"}`, rec.Body.String())
	})

	t.Run("invalid payload", func(t *testing.T) {
		repo := &fakeCategoriesRepo{}
		handler := NewHandler(repo)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString(`not-json`))
		handler.HandlePost(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
