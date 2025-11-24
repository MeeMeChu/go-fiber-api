package repository

import (
	"go-fiber-api/model"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Token interface {
	Create(tx *gorm.DB, token *model.Token) error
	FindByToken(db *gorm.DB, tokenString string) (*model.Token, error)
	DeleteByToken(tx *gorm.DB, tokenString string) error
	DeleteExpiredTokens(tx *gorm.DB) error
	DeleteByUserId(tx *gorm.DB, userId uuid.UUID) error
}

type token struct {
	logger *slog.Logger
}

func NewToken(logger *slog.Logger) Token {
	return &token{
		logger: logger,
	}
}

func (t *token) Create(tx *gorm.DB, token *model.Token) error {
	if err := tx.Create(token).Error; err != nil {
		t.logger.Error("failed to create token", "error", err)
		return err
	}
	return nil
}

func (t *token) FindByToken(db *gorm.DB, tokenString string) (*model.Token, error) {
	token := &model.Token{}
	if err := db.Where("token = ? AND expires > ?", tokenString, time.Now()).First(token).Error; err != nil {
		return nil, err
	}
	return token, nil
}

func (t *token) DeleteByToken(tx *gorm.DB, tokenString string) error {
	if err := tx.Where("token = ?", tokenString).Delete(&model.Token{}).Error; err != nil {
		t.logger.Error("failed to delete token", "error", err)
		return err
	}
	return nil
}

func (t *token) DeleteExpiredTokens(tx *gorm.DB) error {
	if err := tx.Where("expires < ?", time.Now()).Delete(&model.Token{}).Error; err != nil {
		t.logger.Error("failed to delete expired tokens", "error", err)
		return err
	}
	return nil
}

func (t *token) DeleteByUserId(tx *gorm.DB, userId uuid.UUID) error {
	if err := tx.Where("user_id = ?", userId).Delete(&model.Token{}).Error; err != nil {
		t.logger.Error("failed to delete tokens by user_id", "error", err)
		return err
	}
	return nil
}
