package model

type CartItem struct {
	ID uint

	CartID uint

	ProductID uint
	VariantID *uint

	ProductName string

	Image string

	Price float64

	Qty int

	Subtotal float64

	IsSelected bool `gorm:"default:true"`
}
