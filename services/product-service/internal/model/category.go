// =============================
// internal/model/category.go
// =============================
package model

import "time"

type Category struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"unique"`
	Slug      string `gorm:"unique"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Products []Product
}
