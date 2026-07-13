package main

import (
	"product-service/internal/handler"
	"product-service/internal/middleware"
	"product-service/internal/repository"
	"product-service/internal/service"
	"product-service/pkg/database"
	"product-service/pkg/logger"
	"product-service/pkg/storage"
	"product-service/routes"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func main() {

	db := database.Connect()

	database.RunMigration(db)
	logger.Init()
	r := gin.New()

	r.Use(middleware.Recovery())

	r.Use(middleware.RequestID())

	r.Use(middleware.Logger())

	r.Use(cors.New(
		middleware.CORS(),
	))

	r.Use(middleware.SecurityHeaders())

	// repository

	productRepo := repository.NewProductRepository(db)

	categoryRepo := repository.NewCategoryRepository(db)

	// service

	cloud, err := storage.NewCloudinary()

	if err != nil {
		panic(err)
	}

	database.ConnectRedis()
	redisClient := database.RDB

	productService := service.NewProductService(
		productRepo,
		cloud,
		redisClient,
	)

	categoryService := service.NewCategoryService(
		categoryRepo,
	)

	// handler

	productHandler := handler.NewProductHandler(productService)

	categoryHandler := handler.NewCategoryHandler(categoryService)

	// router

	routes.SetupRoutes(
		r,
		productHandler,
		categoryHandler,
	)

	r.Run(":8082")

}
