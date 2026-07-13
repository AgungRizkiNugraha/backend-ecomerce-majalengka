package dto

type CreateProductRequest struct {
	Name        string  `form:"name"`
	Description string  `form:"description"`
	Price       float64 `form:"price"`
	Stock       int     `form:"stock"`
	CategoryID  uint    `form:"category_id"`
}
