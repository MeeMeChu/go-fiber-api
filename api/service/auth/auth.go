package auth

import (
	"go-fiber-api/api/repository"
	"go-fiber-api/api/service/auth/command"
	"log/slog"

	"github.com/mehdihadeli/go-mediatr"
	"gorm.io/gorm"
)

func NewService(logger *slog.Logger, db *gorm.DB, userRepo repository.User, tokenRepo repository.Token) {
	loginService := command.NewLogin(logger, db, userRepo, tokenRepo)
	registerService := command.NewRegister(logger, db, userRepo)
	refreshService := command.NewRefresh(logger, db, tokenRepo)
	logoutService := command.NewLogout(logger, db, tokenRepo)

	err := mediatr.RegisterRequestHandler(loginService)
	if err != nil {
		panic(err)
	}

	err = mediatr.RegisterRequestHandler(registerService)
	if err != nil {
		panic(err)
	}

	err = mediatr.RegisterRequestHandler(refreshService)
	if err != nil {
		panic(err)
	}

	err = mediatr.RegisterRequestHandler(logoutService)
	if err != nil {
		panic(err)
	}
}
