package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect() *gorm.DB {

	// connect ke database default postgres
	adminDSN := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=postgres port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_PORT"),
	)

	var adminDB *gorm.DB
	var err error

	// retry connect postgres
	for i := 1; i <= 10; i++ {
		adminDB, err = gorm.Open(postgres.Open(adminDSN), &gorm.Config{})
		if err == nil {
			break
		}

		log.Printf("⏳ Waiting postgres... (%d/10)", i)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		panic("❌ failed connect postgres")
	}

	dbName := os.Getenv("DB_NAME")

	// cek database
	var exists bool

	query := fmt.Sprintf(
		"SELECT EXISTS(SELECT datname FROM pg_catalog.pg_database WHERE datname = '%s')",
		dbName,
	)

	adminDB.Raw(query).Scan(&exists)

	// kalau belum ada → create db
	if !exists {
		log.Println("🚀 Creating database:", dbName)

		adminDB.Exec("CREATE DATABASE " + dbName)
	}

	// connect ke database tujuan
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		dbName,
		os.Getenv("DB_PORT"),
	)

	var db *gorm.DB

	for i := 1; i <= 10; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("✅ Database connected")
			return db
		}

		log.Printf("⏳ Waiting database... (%d/10)", i)
		time.Sleep(3 * time.Second)
	}

	panic("❌ failed connect database")
}
