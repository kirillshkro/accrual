package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kirillshkro/accrual/internal/config"
	"github.com/kirillshkro/accrual/internal/handlers"
)

func main() {
	// Initialize the application configuration
	config := config.MustConfig()
	initDB(config)
	router := mustSetupRouter()
	log.Fatal(http.ListenAndServe(config.RunAddress, router))
}

func mustSetupRouter() *gin.Engine {
	router := gin.New()
	router.POST("/api/goods", handlers.SetGoods)
	router.POST("/api/orders", handlers.SetOrder)
	router.GET("/api/orders/{number}", handlers.GetOrderWithdraw)
	router.Use(gin.Logger())
	return router
}

func initDB(cfg *config.AppConfig) {
}
