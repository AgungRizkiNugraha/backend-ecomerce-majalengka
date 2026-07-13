package model

import "time"

type InventoryHistory struct {
	ID uint `gorm:"primaryKey"`

	ProductID uint

	Type string

	Qty int

	StockBefore int
	StockAfter  int

	Note string

	CreatedAt time.Time
}
