package service

import (
	"auth-service/internal/model"
	"auth-service/internal/repository"
	"auth-service/pkg/email"
	emailPkg "auth-service/pkg/email"
	"auth-service/pkg/jwt"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repository.UserRepository
}

func NewAuthService(r *repository.UserRepository) *AuthService {
	return &AuthService{r}
}

func (s *AuthService) Register(name, emailStr, password, role string) error {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 10)

	if role == "" {
		role = "USER"
	}

	verifyToken := uuid.NewString()
	fmt.Println("TOKEN REGISTER :", verifyToken)

	user := model.User{
		Name:        name,
		Email:       emailStr,
		Password:    string(hash),
		Role:        role,
		IsVerified:  false,
		VerifyToken: verifyToken,
	}

	if err := s.repo.Create(&user); err != nil {
		return err
	}

	fmt.Println("TOKEN DB :", user.VerifyToken)

	link := "http://localhost:5173/verify-email?token=" + verifyToken
	fmt.Println("LINK :", link)

	return email.Send(
		user.Email,
		"Verifikasi Email",
		"Halo "+user.Name+",\n\nKlik link verifikasi:\n"+link,
	)
}

func (s *AuthService) Login(emailStr, password string) (string, error) {
	user, err := s.repo.FindByEmail(emailStr)
	if err != nil {
		return "", errors.New("user tidak ditemukan")
	}

	// 🔥 TARUH DI SINI
	if !user.IsVerified {
		return "", errors.New("email belum diverifikasi")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("password salah")
	}

	return jwt.GenerateToken(user.ID, user.Email, user.Role)
}

func (s *AuthService) ForgotPassword(emailStr string) error {
	user, err := s.repo.FindByEmail(emailStr)
	if err != nil {
		return nil
	}

	token := uuid.NewString()
	exp := time.Now().Add(15 * time.Minute)

	user.ResetToken = token
	user.ResetTokenExp = &exp
	s.repo.Update(user)

	link := "http://localhost:5173/reset-password?token=" + token

	return email.Send(user.Email, "Reset Password",
		"Halo "+user.Name+",\nKlik link berikut:\n"+link)
}

func (s *AuthService) ResetPassword(token, newPassword string) error {
	user, err := s.repo.FindByResetToken(token)
	if err != nil {
		return errors.New("token tidak valid")
	}

	if time.Now().After(*user.ResetTokenExp) {
		return errors.New("token expired")
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(newPassword), 10)

	user.Password = string(hash)
	user.ResetToken = ""

	return s.repo.Update(user)
}

func (s *AuthService) VerifyEmail(token string) error {
	fmt.Println("================================")
	fmt.Println("VERIFY EMAIL DIPANGGIL")
	fmt.Println("TOKEN:", token)

	user, err := s.repo.FindByVerifyToken(token)
	if err != nil {
		fmt.Println("USER TIDAK DITEMUKAN")
		return errors.New("token tidak valid")
	}

	fmt.Println("EMAIL:", user.Email)
	fmt.Println("IS VERIFIED SEBELUM:", user.IsVerified)
	fmt.Println("VERIFY TOKEN SEBELUM:", user.VerifyToken)

	user.IsVerified = true
	user.VerifyToken = ""

	err = s.repo.Update(user)
	if err != nil {
		fmt.Println("UPDATE ERROR:", err)
		return err
	}

	fmt.Println("UPDATE BERHASIL")

	return nil
}

func (s *AuthService) ResendVerification(emailStr string) error {
	user, err := s.repo.FindByEmail(emailStr)
	if err != nil {
		return nil // jangan kasih tau email ada/tidak
	}

	// kalau sudah verifikasi → tidak perlu kirim lagi
	if user.IsVerified {
		return errors.New("email sudah diverifikasi")
	}

	// generate token baru
	token := uuid.NewString()
	user.VerifyToken = token

	err = s.repo.Update(user)
	if err != nil {
		return err
	}

	link := "http://localhost:8081/api/auth/verify-email?token=" + token

	return emailPkg.Send(
		user.Email,
		"Verifikasi Email",
		"Halo "+user.Name+",\n\nKlik link berikut untuk verifikasi:\n"+link,
	)
}

func (s *AuthService) GetAllUsers() ([]model.User, error) {
	return s.repo.GetAllUsers()
}
