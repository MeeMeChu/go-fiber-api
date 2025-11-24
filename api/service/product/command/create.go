package command

import (
	"context"
	"go-fiber-api/api/repository"
	"go-fiber-api/model"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Create struct {
	logger      *slog.Logger
	db          *gorm.DB
	productRepo repository.Product
}

type CreateRequest struct {
	Name        string
	Description string
	Price       float64
}

type CreateResult struct {
	Success     bool
	Name        string
	Description string
	Price       float64
}

func NewCreate(logger *slog.Logger, db *gorm.DB, productRepo repository.Product) *Create {
	return &Create{
		logger:      logger,
		db:          db,
		productRepo: productRepo,
	}
}

func (c *Create) Handle(ctx context.Context, req CreateRequest) (*CreateResult, error) {

	createProductModel := model.Product{
		ProductId:   uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := c.productRepo.Create(c.db, &createProductModel)

	if err != nil {
		c.logger.Error("failed to create product", "error", err)
		return nil, err
	}

	response := &CreateResult{
		Success:     true,
		Name:        createProductModel.Name,
		Description: createProductModel.Description,
		Price:       createProductModel.Price,
	}

	return response, nil
}
