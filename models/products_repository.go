package models

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductFilters struct {
	CategoryCode  string
	PriceLessThan *decimal.Decimal
}

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{db: db}
}

func (r *ProductsRepository) GetAllProducts(offset, limit int, filters ProductFilters) ([]Product, int64, error) {
	query := r.db.Model(&Product{})
	query = applyProductFilters(query, filters)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var products []Product
	if err := query.Preload("Category").Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}
	return products, total, nil
}

func (r *ProductsRepository) GetProductByCode(code string) (Product, error) {
	var product Product
	if err := r.db.Preload("Category").Preload("Variants").Where("code = ?", code).First(&product).Error; err != nil {
		return Product{}, err
	}
	return product, nil
}

func applyProductFilters(query *gorm.DB, filters ProductFilters) *gorm.DB {
	if filters.CategoryCode != "" {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").Where("categories.code = ?", filters.CategoryCode)
	}
	if filters.PriceLessThan != nil {
		query = query.Where("products.price < ?", filters.PriceLessThan)
	}
	return query
}
