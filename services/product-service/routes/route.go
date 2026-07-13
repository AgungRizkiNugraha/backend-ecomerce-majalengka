package routes

import (
	"product-service/internal/handler"
	"product-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	productHandler *handler.ProductHandler,
	categoryHandler *handler.CategoryHandler,
) {

	// ======================
	// PRODUCT
	// ======================

	product := r.Group("/api/products")

	product.GET("", productHandler.GetAll)
	product.GET("/:id", productHandler.GetByID)

	productAdmin := product.Group("")

	productAdmin.Use(
		middleware.AuthMiddleware(),
		middleware.AdminOnly(),
	)

	{
		productAdmin.POST("", productHandler.Create)
		productAdmin.PUT("/:id", productHandler.Update)
		productAdmin.DELETE("/:id", productHandler.Delete)
		productAdmin.POST("/:id/variants", productHandler.AddVariant)
		productAdmin.PUT("/variants/:variantId", productHandler.UpdateVariant)
		productAdmin.DELETE("/variants/:variantId", productHandler.DeleteVariant)
		product.GET("/slug/:slug", productHandler.GetBySlug)
	}

	// ======================
	// CATEGORY
	// ======================

	category := r.Group("/api/products/categories")

	category.GET("", categoryHandler.GetAll)

	categoryAdmin := category.Group("")

	categoryAdmin.Use(
		middleware.AuthMiddleware(),
		middleware.AdminOnly(),
	)

	{
		categoryAdmin.POST("", categoryHandler.Create)
		categoryAdmin.PUT("/:id", categoryHandler.Update)
		categoryAdmin.DELETE("/:id", categoryHandler.Delete)
	}
}
