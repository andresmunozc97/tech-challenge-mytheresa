package models

import "gorm.io/gorm"

// Category represents the category of a product.
// It includes a unique code and its name.
// Category can be used to describe the type of hte product i.e clothing, accesory...
type Category struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;not null" json:"code"`
	Name string `gorm:"not null" json:"name"`
}

type CategoryDB struct {
	db *gorm.DB
}

func (p *Category) TableName() string {
	return "product_categories"
}

func NewCategoryDB(db *gorm.DB) *CategoryDB {
	return &CategoryDB{
		db: db,
	}
}

func (r *CategoryDB) GetAllCategories() ([]Category, error) {
	var categories []Category
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *CategoryDB) CreateCategory(category Category) (*Category, error) {
	if err := r.db.Create(&category).Error; err != nil {
		return nil, err
	}

	return &category, nil
}
