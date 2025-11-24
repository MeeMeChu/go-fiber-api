package query

import (
	"context"
	"go-fiber-api/api/repository"
	"go-fiber-api/model"
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductById struct {
	logger      *slog.Logger
	db          *gorm.DB
	productRepo repository.Product
}

type ProductByIdRequest struct {
	ProductId uuid.UUID
}

type ProductByIdResult struct {
	model.Product
}

func NewProductById(logger *slog.Logger, db *gorm.DB, productRepo repository.Product) *ProductById {
	return &ProductById{
		logger:      logger,
		db:          db,
		productRepo: productRepo,
	}
}

func (p *ProductById) Handle(ctx context.Context, request ProductByIdRequest) (*ProductByIdResult, error) {
	product, err := p.productRepo.FindById(p.db, request.ProductId)

	if err != nil {
		p.logger.Error("failed to get product by id", "error", err)
		return nil, err
	}

	response := &ProductByIdResult{
		*product,
	}

	return response, nil
}
