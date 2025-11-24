package command

import (
	"context"
	"errors"
	"go-fiber-api/api/repository"
	"go-fiber-api/model"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Register struct {
	logger   *slog.Logger
	db       *gorm.DB
	userRepo repository.User
}

type RegisterRequest struct {
	Username  string  `json:"username"`
	Password  string  `json:"password"`
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
}

type RegisterResult struct {
	Message string `json:"message"`
}

func NewRegister(logger *slog.Logger, db *gorm.DB, userRepo repository.User) *Register {
	return &Register{
		logger:   logger,
		db:       db,
		userRepo: userRepo,
	}
}

func (r *Register) Handle(ctx context.Context, req *RegisterRequest) (*RegisterResult, error) {
	// Check if username already exists
	existingUser, _ := r.userRepo.FindByUsername(r.db, req.Username)
	if existingUser != nil {
		return nil, errors.New("username already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		r.logger.Error("failed to hash password", "error", err)
		return nil, err
	}

	// Create user
	user := &model.User{
		Username:  req.Username,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	if err := r.userRepo.Create(r.db, user); err != nil {
		return nil, err
	}

	return &RegisterResult{Message: "User registered successfully"}, nil
}
