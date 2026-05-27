package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kirillshkro/accrual/internal/config"
	"github.com/kirillshkro/accrual/internal/handlers"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Initialize the application configuration
	config := config.MustConfig()
	db, err := initDB(config)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	service := handlers.NewService(db)
	router := mustSetupRouter(service)
	log.Fatal(http.ListenAndServe(config.RunAddress, router))
}

func mustSetupRouter(s *handlers.Service) *gin.Engine {
	router := gin.New()
	router.POST("/api/goods", s.SetGoods)
	router.POST("/api/orders", s.SetOrder)
	router.GET("/api/orders/{number}", s.GetOrderWithdraw)
	router.Use(gin.Logger())
	return router
}

func initDB(cfg *config.AppConfig) (*gorm.DB, error) {
	// Initialize the database connection here
	dbLog := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURI), &gorm.Config{
		Logger: logger.NewSlogLogger(dbLog, logger.Config{
			SlowThreshold:        500 * time.Millisecond,
			Colorful:             true,
			LogLevel:             logger.Info,
			ParameterizedQueries: false,
		}),
	})
	return db, err
}
