package product_handler

import (
	"go-fiber-api/api/service/product/query"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/mehdihadeli/go-mediatr"
)

func ProductById(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		productId, err := uuid.Parse(id)
		if err != nil {
			logger.Error("invalid product id", "id", productId, "error", err)
			return c.Status(fiber.StatusBadRequest).SendString("Invalid product id")
		}

		request := query.ProductByIdRequest{
			ProductId: productId,
		}
		response, err := mediatr.Send[query.ProductByIdRequest, *query.ProductByIdResult](c.Context(), request)
		if err != nil {
			logger.Error("failed to get product by id", "error", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}
		return c.Status(fiber.StatusOK).JSON(response)
	}
}
