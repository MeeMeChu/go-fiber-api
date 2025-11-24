package auth_handler

import (
	"go-fiber-api/api/service/auth/command"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/mehdihadeli/go-mediatr"
)

func Refresh(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		request := &command.RefreshRequest{}

		if err := c.BodyParser(request); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		response, err := mediatr.Send[*command.RefreshRequest, *command.RefreshResult](c.Context(), request)

		if err != nil {
			logger.Error("failed to refresh token", "error", err)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(response)
	}
}
