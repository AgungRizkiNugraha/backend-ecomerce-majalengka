package model

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID uint `gorm:"primaryKey"`

	Name        string
	Slug        string `gorm:"unique"`
	Description string

	SKU string `gorm:"unique"`

	Price float64
	Stock int

	Status string `gorm:"default:'active'"`

	Rating      float64 `gorm:"default:0"`
	ReviewCount int     `gorm:"default:0"`

	Thumbnail string

	// ====================
	// DIMENSION
	// ====================

	Weight float64

	Length float64
	Width  float64
	Height float64

	// ====================
	// DISCOUNT
	// ====================

	DiscountPrice *float64

	DiscountStart *time.Time
	DiscountEnd   *time.Time

	// ====================
	// ANALYTICS
	// ====================

	ViewCount int `gorm:"default:0"`
	SoldCount int `gorm:"default:0"`

	CategoryID uint
	Category   Category

	Images   []ProductImage
	Variants []Variant

	DeletedAt gorm.DeletedAt `gorm:"index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
