package models

import (
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{db: db}
}

func (r *ProductsRepository) GetCategories() ([]Category, error) {
	var categories []Category
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *ProductsRepository) CreateCategory(code, name string) (*Category, error) {
	category := Category{
		Code: code,
		Name: name,
	}

	if err := r.db.Create(&category).Error; err != nil {
		return nil, err
	}

	return &category, nil
}

func (r *ProductsRepository) GetProducts(
	offset, limit int,
	categoryCode *string,
	priceLessThan *float64,
) ([]Product, int64, error) {

	var (
		products []Product
		total    int64
	)

	query := r.db.
		Model(&Product{}).
		Joins("LEFT JOIN categories ON categories.id = products.category_id").
		Preload("Variants").
		Preload("Category")

	if categoryCode != nil {
		query = query.Where("categories.code = ?", *categoryCode)
	}

	if priceLessThan != nil {
		query = query.Where("products.price < ?", *priceLessThan)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.
		Offset(offset).
		Limit(limit).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *ProductsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product

	err := r.db.
		Preload("Variants").
		Preload("Category").
		Where("code = ?", code).
		First(&product).Error

	if err != nil {
		return nil, err
	}

	return &product, nil
}
