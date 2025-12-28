package models

import (
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func (r *ProductsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product

	err := r.db.
		Preload("Variants").
		Where("code = ?", code).
		First(&product).Error

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetProducts(
	offset, limit int,
	categoryCode *string,
) ([]Product, int64, error) {
	var (
		products []Product
		total    int64
	)

	query := r.db.Model(&Product{}).
		Joins("LEFT JOIN categories ON categories.id = products.category_id")

	if categoryCode != nil {
		query = query.Where("Categories .code = ?", *categoryCode)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.
		Preload("Variants").
		Offset(offset).
		Limit(limit).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil

}
