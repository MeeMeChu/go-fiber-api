package main

import (
	"go-fiber-api/api"
	"go-fiber-api/api/repository"
	"go-fiber-api/api/service/auth"
	"go-fiber-api/api/service/product"
	"go-fiber-api/config/database"
	"go-fiber-api/config/environment"
	"go-fiber-api/lib/logging"
	"go-fiber-api/model"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	log := logging.New()

	environment.LoadEnvironment()

	db := database.Connect(environment.GetString("DSN_DATABASE"))

	// region Repository
	productRepo := repository.NewProduct(log.Slogger)
	userRepo := repository.NewUser(log.Slogger)
	tokenRepo := repository.NewToken(log.Slogger)
	// endregion

	// region Service
	product.NewService(log.Slogger, db, productRepo)
	auth.NewService(log.Slogger, db, userRepo, tokenRepo)
	// endregion

	// region Migrations
	if err := db.AutoMigrate(&model.User{}, &model.Token{}, &model.Product{}); err != nil {
		log.Slogger.Error("Migration failed", "error", err)
	}
	// endregion

	// region Routes
	api.Register(app, log.Slogger)
	// endregion

	app.Listen(":" + environment.GetString("PORT"))
}
