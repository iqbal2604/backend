package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/iqbal2604/backend/config"
	handler "github.com/iqbal2604/backend/internal/handler/http"
	"github.com/iqbal2604/backend/internal/middleware"
	postgresRepo "github.com/iqbal2604/backend/internal/repository/postgres"
	"github.com/iqbal2604/backend/internal/usecase"
	"github.com/iqbal2604/backend/pkg/database"
)

func main() {
	// Load config
	cfg := config.Load()

	// Init DB
	db := database.NewPostgresDB(cfg)
	defer db.Close()

	// Init layers (Dependency Injection manual)
	itemRepo := postgresRepo.NewItemRepository(db)
	itemUsecase := usecase.NewItemUsecase(itemRepo)
	itemHandler := handler.NewItemHandler(itemUsecase)

	// Setup Gin
	r := gin.Default()
	r.Use(middleware.CORS())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := r.Group("/api/v1")
	itemHandler.RegisterRoutes(api)

	// Start server
	log.Printf("Server running on port %s", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
