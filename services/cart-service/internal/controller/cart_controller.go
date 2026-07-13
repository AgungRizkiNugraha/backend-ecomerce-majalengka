package controller

import (
	"cart-service/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AddToCartRequest struct {
	ProductID uint `json:"product_id"`
	Qty       int  `json:"qty"`
}

type UpdateQtyRequest struct {
	Qty int `json:"qty" binding:"required,min=1"`
}

type SelectItemRequest struct {
	Selected bool `json:"selected"`
}

func AddToCartController(c *gin.Context) {

	var req AddToCartRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id type",
		})
		return
	}

	input := service.AddToCartInput{
		UserID:    userID,
		ProductID: req.ProductID,
		Qty:       req.Qty,
	}

	err := service.AddToCartService(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "item added to cart",
	})
}

func GetCartController(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}
	userID, ok := userIDValue.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid user id type",
		})
		return
	}

	cart, err := service.GetCartService(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return

	}
	c.JSON(http.StatusOK, cart)
}

func UpdateQtyController(c *gin.Context) {
	id, _ := strconv.Atoi(
		c.Param("id"),
	)

	var req UpdateQtyRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})

		return
	}
	err := service.UpdateQtyService(
		uint(id),
		int(req.Qty),
	)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"Message": "jumlah di perbaharui",
	})
}

func RemoveItemController(c *gin.Context) {
	id, _ := strconv.Atoi(
		c.Param("id"),
	)
	err := service.RemoveItemService(uint(id))
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "item di hapus",
	})

}

func ClearCartController(c *gin.Context) {
	userID := c.GetUint("user_id")
	err := service.ClearCartService(userID)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(200, gin.H{
		"message": "cart berhasil kosongkan",
	})
}

func SelectItemController(c *gin.Context) {

	id, _ := strconv.Atoi(c.Param("id"))

	var req service.SelectItemRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := service.SelectItemService(
		uint(id),
		req.Selected,
	)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "updated",
	})
}

func SummaryController(c *gin.Context) {

	userID := c.GetUint("user_id")

	data, err := service.CartSummaryService(userID)

	if err != nil {

		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, data)
}
