package model

import "time"

type User struct {
	ID       uint `gorm:"primaryKey"`
	Name     string
	Email    string `gorm:"uniqueIndex"`
	Password string
	Role     string

	IsVerified  bool
	VerifyToken string

	ResetToken    string
	ResetTokenExp *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}
