package repository

import (
	"go-fiber-api/model"
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User interface {
	// get
	FindByUsername(db *gorm.DB, username string) (*model.User, error)
	FindById(db *gorm.DB, userId uuid.UUID) (*model.User, error)
	// create
	Create(tx *gorm.DB, user *model.User) error
}

type user struct {
	logger *slog.Logger
}

func NewUser(logger *slog.Logger) User {
	return &user{
		logger: logger,
	}
}

func (u *user) FindByUsername(db *gorm.DB, username string) (*model.User, error) {
	user := &model.User{}
	if err := db.Where("username = ?", username).First(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (u *user) FindById(db *gorm.DB, userId uuid.UUID) (*model.User, error) {
	user := &model.User{}
	if err := db.Where("user_id = ?", userId).First(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (u *user) Create(tx *gorm.DB, user *model.User) error {
	if err := tx.Create(user).Error; err != nil {
		u.logger.Error("failed to create user", "error", err)
		return err
	}
	return nil
}
