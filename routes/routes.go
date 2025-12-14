package routes

import (
	"user-service/internal/database"
	"user-service/internal/handler"
	"user-service/internal/middleware"
	"user-service/internal/repository"
	"user-service/internal/service"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// Initialize dependencies
	userRepo := repository.NewUserRepository(database.GetDB())
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Health check (public)
	app.Get("/health", userHandler.HealthCheck)

	// API routes
	api := app.Group("/api")

	// Public user routes
	api.Get("/users/search", userHandler.SearchUsers)
	api.Get("/users/:username", userHandler.GetUserByUsername)
	api.Get("/users/by-id/:id", userHandler.GetUserByID)
	api.Get("/users/stats", userHandler.GetStatistics)

	// Protected user routes
	user := api.Group("/user", middleware.AuthMiddleware())

	// Validate endpoint (prints body and headers)
	user.Post("/validate", userHandler.Validate)

	// Current user endpoints
	user.Get("/me", userHandler.GetMe)
	user.Put("/me", userHandler.UpdateMe)

	// Profile endpoints
	user.Get("/profile", userHandler.GetProfile)
	user.Put("/profile", userHandler.UpdateProfile)

	// Settings endpoints
	user.Get("/settings", userHandler.GetSettings)
	user.Put("/settings", userHandler.UpdateSettings)

	// Saved searches endpoints
	user.Get("/saved-searches", userHandler.GetSavedSearches)
	user.Post("/saved-searches", userHandler.CreateSavedSearch)
	user.Put("/saved-searches/:id", userHandler.UpdateSavedSearch)
	user.Delete("/saved-searches/:id", userHandler.DeleteSavedSearch)

	// Activity log
	user.Get("/activities", userHandler.GetActivities)
}
