package main

import (
	"auth-service/internal/handler"
	"auth-service/internal/middleware"
	"auth-service/internal/repository"
	"auth-service/internal/service"
	"auth-service/pkg/database"
	"auth-service/pkg/logger"
	"auth-service/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	db := database.Connect()

	database.ConnectRedis()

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

	repo := repository.NewUserRepository(db)

	svc := service.NewAuthService(repo)

	h := handler.NewAuthHandler(svc)

	routes.SetupRoutes(r, h)

	r.Run(":8081")
}