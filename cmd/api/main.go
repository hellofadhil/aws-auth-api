package main

import (
	"log"
	"os"

	"auth-api/internal/config"
	"auth-api/internal/database"
	"auth-api/internal/models"
	"auth-api/internal/server"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf(".env not loaded: %v", err)
	}

	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "migrate":
		if err := db.AutoMigrate(&models.User{}); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}

		log.Println("database migration completed")
		return
	case "serve":
	default:
		log.Fatalf("unknown command: %s", command)
	}

	router := server.NewRouter(db, cfg)

	log.Printf("auth-api listening on :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
