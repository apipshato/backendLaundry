package routes

import (
	"laundry-backend/handlers"
	"laundry-backend/middleware"

	"github.com/gofiber/fiber/v2"
)

// SetupRoutes registers all API routes to the Fiber app.
func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/login", handlers.Login)
	auth.Post("/change-password", middleware.Protected(), handlers.ChangePassword)

	// User routes (Protected)
	users := api.Group("/users", middleware.Protected())
	users.Get("/", handlers.GetUsers)
	users.Post("/", handlers.CreateUser)
	users.Get("/:id", handlers.GetUser)
	users.Put("/:id", handlers.UpdateUser)
	users.Delete("/:id", handlers.ArchiveUser)
	users.Post("/:id/restore", handlers.RestoreUser)
	users.Delete("/:id/permanent", handlers.PermanentDeleteUser)
}
