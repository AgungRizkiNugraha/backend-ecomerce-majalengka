package model

import "gorm.io/gorm"

type Variant struct {
	gorm.Model
	ID uint `gorm:"primaryKey"`

	ProductID uint

	Name  string
	Value string

	AdditionalPrice float64
	Stock           int
}
