package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/yourname/project/config"
	handler "github.com/yourname/project/internal/handler/http"
	"github.com/yourname/project/internal/middleware"
	postgresRepo "github.com/yourname/project/internal/repository/postgres"
	"github.com/yourname/project/internal/usecase"
	"github.com/yourname/project/pkg/database"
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
