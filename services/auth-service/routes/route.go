package routes

import (
	"auth-service/internal/handler"
	"auth-service/internal/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, h *handler.AuthHandler) {
	api := r.Group("/api/auth")
	{
		api.POST("/register", h.Register)
		api.POST("/login", middleware.LoginRateLimit(5, time.Minute), h.Login)
		api.POST("/forgot-password", h.ForgotPassword)
		api.POST("/reset-password", h.ResetPassword)
		api.GET("/verify-email", h.VerifyEmail)
		api.POST("/logout", middleware.AuthMiddleware(), h.Logout)
	}

	// group admin
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminOnly())
	{
		admin.GET("/dashboard", h.AdminDashboard)
		admin.GET("/users", h.GetAllUsers)
	}
}
