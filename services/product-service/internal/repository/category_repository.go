package repository

import (
	"product-service/internal/model"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db}
}

func (r *CategoryRepository) Create(category *model.Category) error {
	return r.db.Create(category).Error
}

func (r *CategoryRepository) GetAll() (
	[]model.Category,
	error,
) {

	var categories []model.Category

	err := r.db.Find(&categories).Error

	return categories, err
}

func (r *CategoryRepository) Update(
	id string,
	data map[string]interface{},
) error {

	return r.db.
		Model(&model.Category{}).
		Where("id = ?", id).
		Updates(data).Error
}

func (r *CategoryRepository) Delete(
	id string,
) error {

	return r.db.
		Delete(&model.Category{}, id).Error
}
