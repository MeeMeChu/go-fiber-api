package command

import (
	"context"
	"go-fiber-api/api/repository"
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Logout struct {
	logger    *slog.Logger
	db        *gorm.DB
	tokenRepo repository.Token
}

type LogoutRequest struct {
	UserID uuid.UUID `json:"user_id"`
}

type LogoutResult struct {
	Message string `json:"message"`
}

func NewLogout(logger *slog.Logger, db *gorm.DB, tokenRepo repository.Token) *Logout {
	return &Logout{
		logger:    logger,
		db:        db,
		tokenRepo: tokenRepo,
	}
}

func (l *Logout) Handle(ctx context.Context, req *LogoutRequest) (*LogoutResult, error) {
	// Delete all tokens for user
	if err := l.tokenRepo.DeleteByUserId(l.db, req.UserID); err != nil {
		l.logger.Error("failed to delete user tokens", "error", err)
		return nil, err
	}

	return &LogoutResult{Message: "Logged out successfully"}, nil
}
