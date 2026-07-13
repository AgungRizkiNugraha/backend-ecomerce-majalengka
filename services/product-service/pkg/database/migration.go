package database

import (
	"product-service/internal/model"

	"gorm.io/gorm"
)

func RunMigration(
	db *gorm.DB,
) {

	db.AutoMigrate(
		&model.Category{},
		&model.Product{},
		&model.ProductImage{},
		&model.Variant{},
		&model.InventoryHistory{},
	)
}
