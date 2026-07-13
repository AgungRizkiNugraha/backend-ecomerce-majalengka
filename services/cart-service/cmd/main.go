package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"time"

	"cart-service/internal/config"
	"cart-service/internal/middleware"
	"cart-service/internal/route"

	"github.com/Depado/ginprom"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.uber.org/zap"
)

// @host localhost:8080
// @schemes http

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
func main() {

	// set gin mode production
	if os.Getenv("APP_ENV") == "local" {
		gin.SetMode(gin.ReleaseMode)
	}

	// init logger
	config.InitLogger()
	defer config.Logger.Sync()

	// connect database & redis
	config.ConnectDB()
	config.ConnectRedis()

	// init gin
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.RequestIDMiddleware())

	// open telemetry
	r.Use(otelgin.Middleware("cart-service"))

	// prometheus metrics
	prom := ginprom.New(
		ginprom.Engine(r),
		ginprom.Subsystem("cart_service"),
		ginprom.Path("/metrics"),
	)

	r.Use(prom.Instrument())

	// middleware
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.SecureHeaders())

	// rate limiter
	r.Use(middleware.RateLimiter(
		middleware.RateLimitOptions{
			Prefix:    "rl:global",
			Requests:  1000,
			Window:    1 * time.Minute,
			UseIPOnly: true,
		},
	))

	// limit body request 1MB
	r.Use(func(c *gin.Context) {

		c.Request.Body = http.MaxBytesReader(
			c.Writer,
			c.Request.Body,
			1<<20,
		)

		c.Next()
	})

	// setup routes
	route.SetupRoutes(r)

	// port
	port := os.Getenv("APP_PORT")

	if port == "" {
		port = "8083"
	}

	// http server
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// run server
	go func() {

		config.Logger.Info(
			"Cart Service running",
			zap.String("port", port),
			zap.String("env", os.Getenv("APP_ENV")),
		)

		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {

			config.Logger.Fatal(
				"Server failed",
				zap.Error(err),
			)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt)

	<-quit

	config.Logger.Info("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {

		config.Logger.Fatal(
			"Forced to shutdown",
			zap.Error(err),
		)
	}

	config.Logger.Info("Server exited cleanly")
}
