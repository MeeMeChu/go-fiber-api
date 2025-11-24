package auth_handler

import (
	"go-fiber-api/api/service/auth/command"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/mehdihadeli/go-mediatr"
)

func Logout(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get userId from context (set by AuthMiddleware)
		userId, ok := c.Locals("userId").(uuid.UUID)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized",
			})
		}

		request := &command.LogoutRequest{
			UserID: userId,
		}

		response, err := mediatr.Send[*command.LogoutRequest, *command.LogoutResult](c.Context(), request)

		if err != nil {
			logger.Error("failed to logout", "error", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to logout",
			})
		}

		return c.Status(fiber.StatusOK).JSON(response)
	}
}
