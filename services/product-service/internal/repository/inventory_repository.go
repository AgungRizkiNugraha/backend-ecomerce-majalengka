package repository

import (
	"product-service/internal/model"

	"gorm.io/gorm"
)

type InventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(
	db *gorm.DB,
) *InventoryRepository {

	return &InventoryRepository{db}
}

func (r *InventoryRepository) Create(
	data *model.InventoryHistory,
) error {

	return r.db.Create(data).Error
}
