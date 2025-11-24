package repository

import (
	"go-fiber-api/model"
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product interface {
	FindAll(db *gorm.DB, orderBy string) ([]model.Product, error)
	FindPaginated(db *gorm.DB, orderBy string, limit int, offset int) ([]model.Product, error)
	FindById(db *gorm.DB, productId uuid.UUID) (*model.Product, error)
	Create(tx *gorm.DB, product *model.Product) error
	Update(tx *gorm.DB, product *model.Product) error
	Delete(tx *gorm.DB, productId uuid.UUID) error
}

type product struct {
	logger *slog.Logger
}

func NewProduct(logger *slog.Logger) Product {
	return &product{
		logger: logger,
	}
}

func (p *product) FindAll(db *gorm.DB, orderBy string) ([]model.Product, error) {
	products := []model.Product{}
	if err := db.Order(orderBy).Find(&products).Error; err != nil {
		p.logger.Error("failed to find all products", "error", err)
		return nil, err
	}
	return products, nil
}

func (p *product) FindPaginated(db *gorm.DB, orderBy string, limit int, offset int) ([]model.Product, error) {
	products := []model.Product{}
	if err := db.Order(orderBy).Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		p.logger.Error("failed to find paginated products", "error", err)
		return nil, err
	}
	return products, nil
}

func (p *product) FindById(db *gorm.DB, productId uuid.UUID) (*model.Product, error) {
	product := model.Product{}
	if err := db.Where("product_id = ?", productId).First(&product).Error; err != nil {
		p.logger.Error("failed to find product by product_id", "error", err)
		return nil, err
	}
	return &product, nil
}

func (p *product) Create(tx *gorm.DB, product *model.Product) error {
	if err := tx.Create(product).Error; err != nil {
		p.logger.Error("failed to create product", "error", err)
		return err
	}

	return nil
}

func (p *product) Update(tx *gorm.DB, product *model.Product) error {
	if err := tx.Save(product).Error; err != nil {
		p.logger.Error("failed to update product", "error", err)
		return err
	}
	return nil
}

func (p *product) Delete(tx *gorm.DB, productId uuid.UUID) error {
	if err := tx.Delete(&model.Product{}, productId).Error; err != nil {
		p.logger.Error("failed to delete product", "error", err)
		return err
	}
	return nil
}
