package route

import (
	"cart-service/internal/controller"
	"cart-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	cart := r.Group("/api/cart")
	cart.Use(middleware.AuthMiddleware())
	{
		cart.POST("/add", controller.AddToCartController)
		cart.GET("", controller.GetCartController)
		cart.PUT("/items/:id", controller.UpdateQtyController)
		cart.DELETE("/items/:id", controller.RemoveItemController)
		cart.DELETE("", controller.ClearCartController)
		cart.PUT("/select/:id", controller.SelectItemController)
		cart.GET("/summary", controller.SummaryController)

	}
}
