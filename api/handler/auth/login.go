package auth_handler

import (
	"go-fiber-api/api/service/auth/command"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/mehdihadeli/go-mediatr"
)

func Login(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		request := &command.LoginRequest{}

		if err := c.BodyParser(request); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		response, err := mediatr.Send[*command.LoginRequest, *command.LoginResult](c.Context(), request)

		if err != nil {
			logger.Error("failed to login", "error", err)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(response)
	}
}
