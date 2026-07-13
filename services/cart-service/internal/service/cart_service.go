package service

import (
	"cart-service/internal/cache"
	"cart-service/internal/client"
	"cart-service/internal/config"
	"cart-service/internal/model"
	"errors"
)

type AddToCartInput struct {
	UserID    uint  `json:"user_id"`
	ProductID uint  `json:"product_id"`
	VariantID *uint `json:"variant_id"`
	Qty       int   `json:"qty"`
}

type CartItemResponse struct {
	ID        uint `json:"id"`
	ProductID uint `json:"product_id"`
	Qty       int  `json:"qty"`
}

type CartResponse struct {
	ID     uint               `json:"id"`
	UserID uint               `json:"user_id"`
	Items  []CartItemResponse `json:"items"`
}

type UpdateQtyRequest struct {
	Qty int `json:"qty" binding:"required,min=1"`
}

type CartSummary struct {
	TotalItem int     `json:"total_item"`
	TotalQty  int     `json:"total_qty"`
	Subtotal  float64 `json:"subtotal"`
}

type SelectItemRequest struct {
	Selected bool `json:"selected"`
}

func AddToCartService(input AddToCartInput) error {

	var cart model.Cart

	// cek cart user
	err := config.DB.
		Preload("Items").
		Where("user_id = ?", input.UserID).
		First(&cart).Error

	// kalau cart belum ada
	if err != nil {

		cart = model.Cart{
			UserID: input.UserID,
		}

		if err := config.DB.Create(&cart).Error; err != nil {
			return err
		}
	}

	// cek product sudah ada di cart atau belum
	for i, item := range cart.Items {

		if item.ProductID == input.ProductID {

			cart.Items[i].Qty += input.Qty

			cart.Items[i].Subtotal = float64(cart.Items[i].Qty) * cart.Items[i].Price

			if err := config.DB.Save(&cart.Items[i]).Error; err != nil {

			}
		}
	}

	// tambah item baru
	product, err := client.GetProduct(input.ProductID)
	if err != nil {
		return err
	}
	// validasi product
	if product.Status != "active" {

		return errors.New("product inactive")
	}

	// validasi stock
	if input.Qty > product.Stock {

		return errors.New("stock not enough")
	}

	item := model.CartItem{
		CartID:      cart.ID,
		ProductID:   product.ID,
		VariantID:   input.VariantID,
		ProductName: product.Name,
		Image:       product.Thumbnail,
		Price:       product.Price,
		Qty:         input.Qty,
		Subtotal:    product.Price * float64(input.Qty),
	}

	if err := config.DB.Create(&item).Error; err != nil {
		return err
	}
	// hapus cache
	cache.DeleteCart(input.UserID)

	return nil
}

func GetCartService(UserID uint) (*model.Cart, error) {
	var cart model.Cart

	if cache.GetCart(UserID, &cart) {
		return &cart, nil
	}

	err := config.DB.Preload("Items").Where("user_id = ?", UserID).First(&cart).Error
	if err != nil {
		return nil, err
	}

	for i := range cart.Items {

		product, err := client.GetProduct(cart.Items[i].ProductID)

		if err == nil {

			cart.Items[i].Price = product.Price
			cart.Items[i].Subtotal =
				product.Price * float64(cart.Items[i].Qty)
		}
	}

	config.DB.Save(&cart)
	cache.SaveCart(UserID, cart)

	return &cart, nil
}

func UpdateQtyService(itemID uint, qty int) error {
	var item model.CartItem
	if err := config.DB.First(&item, itemID).Error; err != nil {
		return err
	}

	//ambil data terbaru dari product service
	product, err := client.GetProduct(item.ProductID)
	if err != nil {
		return err
	}

	//validasi stock
	if qty > product.Stock {
		return errors.New("stock tidak mencukupi")
	}

	item.Qty = qty
	item.Price = product.Price

	item.Subtotal = float64(qty) * item.Price

	if err := config.DB.Save(&item).Error; err != nil {
		return err
	}

	var cart model.Cart
	config.DB.First(&cart, item.CartID)

	cache.DeleteCart(cart.UserID)
	return nil

}

func RemoveItemService(itemID uint) error {
	var item model.CartItem
	if err := config.DB.First(&item, itemID).Error; err != nil {
		return errors.New("Item Tidak ditemukan")
	}

	if err := config.DB.Delete(&item).Error; err != nil {
		return err
	}

	cache.DeleteCart(item.CartID)
	return nil

}

func ClearCartService(UserID uint) error {
	var cart model.Cart
	if err := config.DB.Where("user_id=?", UserID).First(&cart).Error; err != nil {
		return err
	}
	if err := config.DB.Where("cart_id=?", cart.ID).
		Delete(&model.CartItem{}).Error; err != nil {
		return err
	}
	cache.DeleteCart(cart.UserID)
	return nil
}

func SelectItemService(
	itemID uint,
	selected bool,
) error {

	var item model.CartItem

	if err := config.DB.First(
		&item,
		itemID,
	).Error; err != nil {

		return err
	}

	item.IsSelected = selected

	if err := config.DB.Save(&item).Error; err != nil {
		return err
	}

	var cart model.Cart
	config.DB.First(&cart, item.CartID)

	cache.DeleteCart(cart.UserID)
	return nil
}

func CartSummaryService(
	userID uint,
) (*CartSummary, error) {

	var cart model.Cart

	err := config.DB.
		Preload("Items").
		Where("user_id = ?", userID).
		First(&cart).Error

	if err != nil {
		return nil, err
	}

	summary := CartSummary{}

	for _, item := range cart.Items {

		if !item.IsSelected {
			continue
		}

		summary.TotalItem++

		summary.TotalQty += item.Qty

		summary.Subtotal += item.Subtotal
	}

	return &summary, nil
}
