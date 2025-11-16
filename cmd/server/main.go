package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/ingfosbreak/go-auth/internal/config"
	"github.com/ingfosbreak/go-auth/internal/database"
	"github.com/ingfosbreak/go-auth/internal/handler"
	"github.com/ingfosbreak/go-auth/internal/repository"
	"github.com/ingfosbreak/go-auth/internal/service"
)

func main() {
	// Load .env / config
    cfg := config.Load()

	// Connect to Postgres
    db := database.ConnectPostgres(cfg)

    // Connect to Redis
    database.ConnectRedis(cfg)

	app := fiber.New()

	// wiring
	repo := repository.NewUserRepository(db)
	service := service.NewUserService(repo)
	authHandler := handler.NewAuthHandler(service)

	handler.RegisterRoutes(app, authHandler)
	
	log.Println("Server running on http://localhost:" + cfg.AppPort)
    app.Listen(":" + cfg.AppPort)
}