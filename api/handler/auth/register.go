package auth_handler

import (
	"go-fiber-api/api/service/auth/command"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/mehdihadeli/go-mediatr"
)

func Register(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		request := &command.RegisterRequest{}

		if err := c.BodyParser(request); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		response, err := mediatr.Send[*command.RegisterRequest, *command.RegisterResult](c.Context(), request)

		if err != nil {
			logger.Error("failed to register", "error", err)
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(response)
	}
}
