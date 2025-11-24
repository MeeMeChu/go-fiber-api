package product

import (
	"go-fiber-api/api/repository"
	"go-fiber-api/api/service/product/command"
	"go-fiber-api/api/service/product/query"
	"log/slog"

	"github.com/mehdihadeli/go-mediatr"
	"gorm.io/gorm"
)

func NewService(logger *slog.Logger, domainDb *gorm.DB, productRepo repository.Product) {
	productService := query.NewProducts(logger, domainDb, productRepo)
	productByIdService := query.NewProductById(logger, domainDb, productRepo)
	createService := command.NewCreate(logger, domainDb, productRepo)

	err := mediatr.RegisterRequestHandler(productService)
	if err != nil {
		panic(err)
	}

	err = mediatr.RegisterRequestHandler(productByIdService)
	if err != nil {
		panic(err)
	}

	err = mediatr.RegisterRequestHandler(createService)
	if err != nil {
		panic(err)
	}

}
