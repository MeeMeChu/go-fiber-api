package command

import (
	"context"
	"errors"
	"go-fiber-api/api/repository"
	jwtUtil "go-fiber-api/lib/jwt"
	"go-fiber-api/model"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

type Refresh struct {
	logger    *slog.Logger
	db        *gorm.DB
	tokenRepo repository.Token
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshResult struct {
	AccessToken     string `json:"access_token"`
	AccessTokenExp  int64  `json:"access_token_exp"`
	RefreshToken    string `json:"refresh_token"`
	RefreshTokenExp int64  `json:"refresh_token_exp"`
}

func NewRefresh(logger *slog.Logger, db *gorm.DB, tokenRepo repository.Token) *Refresh {
	return &Refresh{
		logger:    logger,
		db:        db,
		tokenRepo: tokenRepo,
	}
}

func (r *Refresh) Handle(ctx context.Context, req *RefreshRequest) (*RefreshResult, error) {
	// Validate refresh token from JWT
	claims, err := jwtUtil.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		r.logger.Error("invalid refresh token", "error", err)
		return nil, errors.New("invalid or expired refresh token")
	}

	// Check if token exists in database
	tokenRecord, err := r.tokenRepo.FindByToken(r.db, req.RefreshToken)
	if err != nil {
		r.logger.Error("refresh token not found in database", "error", err)
		return nil, errors.New("invalid or expired refresh token")
	}

	// Verify token belongs to the user
	if tokenRecord.UserID != claims.UserId {
		r.logger.Error("token user mismatch", "tokenUserId", tokenRecord.UserID, "claimsUserId", claims.UserId)
		return nil, errors.New("invalid refresh token")
	}

	// Delete old refresh token
	if err := r.tokenRepo.DeleteByToken(r.db, req.RefreshToken); err != nil {
		r.logger.Error("failed to delete old refresh token", "error", err)
	}

	// Generate new tokens
	accessToken, accessExp, err := jwtUtil.GenerateAccessToken(claims.UserId, claims.Username)
	if err != nil {
		r.logger.Error("failed to generate access token", "error", err)
		return nil, err
	}

	refreshToken, refreshExp, err := jwtUtil.GenerateRefreshToken(claims.UserId, claims.Username)
	if err != nil {
		r.logger.Error("failed to generate refresh token", "error", err)
		return nil, err
	}

	// Save new refresh token to database
	newToken := &model.Token{
		Token:   refreshToken,
		Type:    model.Refresh,
		Expires: time.Unix(refreshExp, 0),
		UserID:  claims.UserId,
	}

	if err := r.tokenRepo.Create(r.db, newToken); err != nil {
		r.logger.Error("failed to save new refresh token", "error", err)
		return nil, err
	}

	return &RefreshResult{
		AccessToken:     accessToken,
		AccessTokenExp:  accessExp,
		RefreshToken:    refreshToken,
		RefreshTokenExp: refreshExp,
	}, nil
}
