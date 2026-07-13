package model

import "time"

type Cart struct {
	ID uint `gorm:"primaryKey"`

	UserID uint `gorm:"unique"`

	Items []CartItem

	CreatedAt time.Time
	UpdatedAt time.Time
}