package model

type ProductImage struct {
	ID        uint `gorm:"primaryKey"`
	ProductID uint
	ImageURL  string
}
