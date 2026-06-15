package catalog

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductsRepository interface {
	GetAllProducts(offset, limit int, filters models.ProductFilters) ([]models.Product, int64, error)
	GetProductByCode(code string) (models.Product, error)
}

type Response struct {
	Total    int64     `json:"total"`
	Products []Product `json:"products"`
}

type Product struct {
	Code     string   `json:"code"`
	Price    float64  `json:"price"`
	Category Category `json:"category"`
}

type ProductDetails struct {
	Code     string    `json:"code"`
	Price    float64   `json:"price"`
	Category Category  `json:"category"`
	Variants []Variant `json:"variants"`
}

type Category struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Variant struct {
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type CatalogHandler struct {
	repo ProductsRepository
}

func NewCatalogHandler(r ProductsRepository) *CatalogHandler {
	return &CatalogHandler{repo: r}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	offset, limit := parsePagination(r)
	filters, err := parseFilters(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	res, total, err := h.repo.GetAllProducts(offset, limit, filters)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	products := make([]Product, len(res))
	for i, p := range res {
		products[i] = mapProduct(p)
	}

	api.OKResponse(w, Response{Total: total, Products: products})
}

func (h *CatalogHandler) HandleGetDetails(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api.ErrorResponse(w, http.StatusNotFound, "product not found")
			return
		}
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	api.OKResponse(w, mapProductDetails(product))
}

func parsePagination(r *http.Request) (int, int) {
	offset := 0
	limit := 10

	if raw := r.URL.Query().Get("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			offset = parsed
		}
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 100 {
		limit = 100
	}

	return offset, limit
}

func parseFilters(r *http.Request) (models.ProductFilters, error) {
	filters := models.ProductFilters{CategoryCode: r.URL.Query().Get("category")}
	if raw := r.URL.Query().Get("price_lt"); raw != "" {
		price, err := decimal.NewFromString(raw)
		if err != nil {
			return models.ProductFilters{}, errors.New("price_lt must be a valid number")
		}
		filters.PriceLessThan = &price
	}
	return filters, nil
}

func mapProduct(p models.Product) Product {
	return Product{
		Code:  p.Code,
		Price: p.Price.InexactFloat64(),
		Category: Category{
			Code: p.Category.Code,
			Name: p.Category.Name,
		},
	}
}

func mapProductDetails(p models.Product) ProductDetails {
	variants := make([]Variant, len(p.Variants))
	for i, v := range p.Variants {
		price := p.Price
		if v.Price != nil {
			price = *v.Price
		}
		variants[i] = Variant{SKU: v.SKU, Name: v.Name, Price: price.InexactFloat64()}
	}

	return ProductDetails{
		Code:     p.Code,
		Price:    p.Price.InexactFloat64(),
		Category: Category{Code: p.Category.Code, Name: p.Category.Name},
		Variants: variants,
	}
}
