package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"cart-service/internal/model"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/Depado/ginprom"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var (
	DB             *gorm.DB
	RDB            *redis.Client
	ctx            = context.Background()
	Logger         *zap.Logger
	Prometheus     *ginprom.Prometheus
	TracerProvider *sdktrace.TracerProvider
)

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system environment variables")
	}
}

func ConnectDB() {
	LoadEnv()

	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// Langkah 1: Connect ke default DB (postgres)
	defaultDSN := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=postgres port=%s sslmode=disable",
		host, user, password, port,
	)

	defaultDB, err := gorm.Open(postgres.Open(defaultDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to default DB: %v", err)
	}

	// Langkah 2: Cek apakah DB tujuan sudah ada
	var exists bool
	checkQuery := fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = '%s')", dbName)
	err = defaultDB.Raw(checkQuery).Scan(&exists).Error
	if err != nil {
		log.Fatalf("Failed to check database existence: %v", err)
	}

	// Langkah 3: Kalau belum ada, buat database
	if !exists {
		createDBQuery := fmt.Sprintf("CREATE DATABASE %s", dbName)
		if err := defaultDB.Exec(createDBQuery).Error; err != nil {
			log.Fatalf("Failed to create database %s: %v", dbName, err)
		}
		log.Printf("Database %s created successfully", dbName)
	}

	// Langkah 4: Connect ke DB utama
	mainDSN := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbName, port,
	)

	db, err := gorm.Open(postgres.Open(mainDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to main DB: %v", err)
	}

	DB = db

	// Pool config
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get sql.DB: %v", err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Auto migrate models
	if err := db.AutoMigrate(model.Cart{}, model.CartItem{}); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("✅ Connected to PostgreSQL and migrated models successfully")
}

func ConnectRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
	})
	_, err := RDB.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Connected to Redis")
}

func SaveRefreshToken(userID uint, token string, duration time.Duration) error {
	return RDB.Set(ctx, getKey(userID), token, duration).Err()
}

func DeleteRefreshToken(userID uint) {
	RDB.Del(ctx, getKey(userID))
}

func ValidateRefreshToken(userID uint, token string) bool {
	val, err := RDB.Get(ctx, getKey(userID)).Result()
	if err != nil {
		return false
	}
	return val == token
}

func getKey(userID uint) string {
	return "refresh_token:user:" + fmt.Sprint(userID)
}

func RedisDB() *redis.Client { return RDB }
func Ctx() context.Context   { return ctx }

func InitLogger() {
	var err error
	Logger, err = zap.NewProduction()
	if err != nil {
		panic(err)
	}
}

func InitPrometheus(r *gin.Engine) {
	Prometheus = ginprom.New(
		ginprom.Engine(r),
		ginprom.Subsystem("auth_service"),
		ginprom.Path("/metrics"),
	)
	r.Use(Prometheus.Instrument())
}

func ShutdownTracer(ctx context.Context) {
	if TracerProvider != nil {
		if err := TracerProvider.Shutdown(ctx); err != nil {
			log.Printf("Error shutting down tracer provider: %v", err)
		}
	}
}
