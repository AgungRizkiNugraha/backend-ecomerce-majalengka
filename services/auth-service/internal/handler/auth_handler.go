package handler

import (
	"auth-service/internal/dto"
	"auth-service/internal/service"
	"auth-service/pkg/jwt"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(s *service.AuthService) *AuthHandler {
	return &AuthHandler{s}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	c.ShouldBindJSON(&req)

	err := h.service.Register(req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "register success"})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	c.ShouldBindJSON(&req)

	token, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "login success", "token": token})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	c.ShouldBindJSON(&req)

	h.service.ForgotPassword(req.Email)

	c.JSON(200, gin.H{"message": "cek email anda"})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	token := c.Query("token")
	var req dto.ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"message": err.Error(),
		})
		return
	}

	err := h.service.ResetPassword(token, req.NewPassword)
	if err != nil {
		c.JSON(400, gin.H{
			"message": err.Error(),
		})
	}

	c.JSON(200, gin.H{"message": "password berhasil diubah"})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {

	token := c.Query("token")

	fmt.Println("TOKEN DARI URL:", token)

	err := h.service.VerifyEmail(token)

	if err != nil {
		fmt.Println(err)
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "email berhasil diverifikasi",
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	token := c.GetHeader("Authorization")
	token = strings.Replace(token, "Bearer ", "", 1)

	jwt.AddToBlacklist(token)

	c.JSON(200, gin.H{"message": "logout berhasil"})
}

func (h *AuthHandler) ResendVerification(c *gin.Context) {
	var req dto.ResendVerificationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	err := h.service.ResendVerification(req.Email)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Jika email belum diverifikasi, link telah dikirim",
	})
}

func (h *AuthHandler) AdminDashboard(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Welcome Admin",
	})
}

func (h *AuthHandler) GetAllUsers(c *gin.Context) {
	users, err := h.service.GetAllUsers()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"data": users,
	})
}
