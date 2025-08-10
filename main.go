package main

import (
	"log"
	"os"
	"todolist_service/internal/application/service"
	"todolist_service/internal/infrastructure/database"
	"todolist_service/internal/infrastructure/repository"
	"todolist_service/internal/interfaces/http/router"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database
	db, err := database.NewPostgresDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repository
	reminderRepo := repository.NewReminderRepository(db.DB)

	// Initialize service
	reminderService := service.NewReminderService(reminderRepo)

	// Setup router
	r := router.SetupRouter(reminderService)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
} 