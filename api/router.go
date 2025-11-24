package api

import (
	auth_handler "go-fiber-api/api/handler/auth"
	product_handler "go-fiber-api/api/handler/product"
	"go-fiber-api/api/middleware"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, logger *slog.Logger) {
	v1 := app.Group("/api/v1")

	// auth routes (public)
	authGroupApi := v1.Group("/auth")
	{
		authGroupApi.Post("/register", auth_handler.Register(logger))
		authGroupApi.Post("/login", auth_handler.Login(logger))
		authGroupApi.Post("/refresh", auth_handler.Refresh(logger))
		authGroupApi.Post("/logout", middleware.AuthMiddleware(), auth_handler.Logout(logger))
	}

	// product routes (protected)
	productGroupApi := v1.Group("/products", middleware.AuthMiddleware())
	{
		productGroupApi.Get("/", product_handler.Products(logger))
		productGroupApi.Get("/:id", product_handler.ProductById(logger))
		productGroupApi.Post("/", product_handler.CreateProduct(logger))
	}
}
