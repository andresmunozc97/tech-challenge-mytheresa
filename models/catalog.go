package models

import (
	"gorm.io/gorm"
)

type CatalogDB struct {
	db *gorm.DB
}

type CatalogFilters struct {
	Category string
	MaxPrice float64
}

func NewCatalogDB(db *gorm.DB) *CatalogDB {
	return &CatalogDB{
		db: db,
	}
}

func (r *CatalogDB) GetAllProducts(offset int, limit int, filters CatalogFilters) ([]Product, error) {
	var products []Product
	query := r.db.Joins("Category").Preload("Category").Preload("Variants")

	// Apply category filter if present
	if filters.Category != "" {
		query = query.Where("\"Category\".\"name\" LIKE ?", "%"+filters.Category+"%")
	}

	// Apply max price filter if present
	if filters.MaxPrice > 0 {
		query = query.Where("price <= ?", filters.MaxPrice)
	}
	if err := query.
		Limit(limit).
		Offset(offset * limit).
		Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *CatalogDB) GetProductDetails(productCode string) (*Product, error) {
	var product Product
	result := r.db.Preload("Category").Preload("Variants").
		Where("code = ?", productCode).
		First(&product)
	if result.Error != nil {
		return nil, result.Error
	}
	// Adjust prices if variant price is 0
	for i := range product.Variants {
		if product.Variants[i].Price.IsZero() {
			product.Variants[i].Price = product.Price
		}
	}

	return &product, nil
}
