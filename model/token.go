package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TokenType string

const (
	Access  TokenType = "Access"
	Refresh TokenType = "Refresh"
)

type Token struct {
	TokenID   uuid.UUID      `gorm:"primaryKey;type:uuid" json:"token_id"`
	Token     string         `gorm:"unique;not null" json:"token"`
	Type      TokenType      `gorm:"type:text;not null" json:"type"`
	Expires   time.Time      `gorm:"not null" json:"expires"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	UserID uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
	User   User      `gorm:"constraint:OnDelete:CASCADE;" json:"-"`
}

func (t *Token) BeforeCreate(tx *gorm.DB) (err error) {
	if t.TokenID == uuid.Nil {
		t.TokenID = uuid.New()
	}
	return
}
