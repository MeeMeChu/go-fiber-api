package command

import (
	"context"
	"errors"
	"go-fiber-api/api/repository"
	jwtUtil "go-fiber-api/lib/jwt"
	"go-fiber-api/model"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Login struct {
	logger    *slog.Logger
	db        *gorm.DB
	userRepo  repository.User
	tokenRepo repository.Token
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResult struct {
	AccessToken     string `json:"access_token"`
	AccessTokenExp  int64  `json:"access_token_exp"`
	RefreshToken    string `json:"refresh_token"`
	RefreshTokenExp int64  `json:"refresh_token_exp"`
}

func NewLogin(logger *slog.Logger, db *gorm.DB, userRepo repository.User, tokenRepo repository.Token) *Login {
	return &Login{
		logger:    logger,
		db:        db,
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
	}
}

func (l *Login) Handle(ctx context.Context, req *LoginRequest) (*LoginResult, error) {
	// Find user by username
	user, err := l.userRepo.FindByUsername(l.db, req.Username)
	if err != nil {
		l.logger.Error("failed to find user by username", "error", err)
		return nil, errors.New("invalid username or password")
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		l.logger.Error("invalid password", "error", err)
		return nil, errors.New("invalid username or password")
	}

	// Generate tokens
	accessToken, accessExp, err := jwtUtil.GenerateAccessToken(user.UserId, user.Username)
	if err != nil {
		l.logger.Error("failed to generate access token", "error", err)
		return nil, err
	}

	refreshToken, refreshExp, err := jwtUtil.GenerateRefreshToken(user.UserId, user.Username)
	if err != nil {
		l.logger.Error("failed to generate refresh token", "error", err)
		return nil, err
	}

	// Save refresh token to database
	token := &model.Token{
		Token:   refreshToken,
		Type:    model.Refresh,
		Expires: time.Unix(refreshExp, 0),
		UserID:  user.UserId,
	}

	if err := l.tokenRepo.Create(l.db, token); err != nil {
		l.logger.Error("failed to save refresh token", "error", err)
		return nil, err
	}

	response := &LoginResult{
		AccessToken:     accessToken,
		AccessTokenExp:  accessExp,
		RefreshToken:    refreshToken,
		RefreshTokenExp: refreshExp,
	}

	return response, nil
}
