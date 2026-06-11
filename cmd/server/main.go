package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/iqbal2604/backend/config"
	_ "github.com/iqbal2604/backend/docs"
	handler "github.com/iqbal2604/backend/internal/handler/http"
	"github.com/iqbal2604/backend/internal/middleware"
	postgresRepo "github.com/iqbal2604/backend/internal/repository/postgres"
	"github.com/iqbal2604/backend/internal/usecase"
	"github.com/iqbal2604/backend/pkg/database"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Project API
// @version         1.0
// @description     Backend
// @host            localhost:8080
// @BasePath        /api/v1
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

	//Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	api := r.Group("/api/v1")
	itemHandler.RegisterRoutes(api)

	// Start server
	log.Printf("Server running on port %s", cfg.AppPort)
	log.Printf("Swagger UI: http://localhost:%s/swagger/index.html", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
