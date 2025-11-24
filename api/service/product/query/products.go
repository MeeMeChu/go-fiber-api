package query

import (
	"context"
	"go-fiber-api/api/repository"
	"go-fiber-api/model"
	"log/slog"

	"gorm.io/gorm"
)

type Products struct {
	logger      *slog.Logger
	db          *gorm.DB
	productRepo repository.Product
}

type ProductsRequest struct {
}

type ProductsResult struct {
	Products []model.Product
}

func NewProducts(logger *slog.Logger, db *gorm.DB, productRepo repository.Product) *Products {
	return &Products{
		logger:      logger,
		db:          db,
		productRepo: productRepo,
	}
}

func (p *Products) Handle(ctx context.Context, request ProductsRequest) (*ProductsResult, error) {
	products, err := p.productRepo.FindAll(p.db, "")

	if err != nil {
		p.logger.Error("failed to get products", "error", err)
		return nil, err
	}

	response := &ProductsResult{
		Products: products,
	}

	return response, nil
}
