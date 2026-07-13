package database

import (
	"auth-service/internal/model"

	"gorm.io/gorm"
)

func RunMigration(
	db *gorm.DB,
) {

	db.AutoMigrate(
		&model.User{},
	)
}
