package handler

import "github.com/gofiber/fiber/v2"
func RegisterRoutes(app *fiber.App, auth *AuthHandler) {
	api := app.Group("/api")
	authGroup := api.Group("/auth")
	
	authGroup.Post("/register", auth.Register)
	authGroup.Post("/login", auth.Login)
}