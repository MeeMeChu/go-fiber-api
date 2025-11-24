package product_handler

import (
	"go-fiber-api/api/service/product/query"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/mehdihadeli/go-mediatr"
)

func Products(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		request := query.ProductsRequest{}

		response, err := mediatr.Send[query.ProductsRequest, *query.ProductsResult](c.Context(), request)

		if err != nil {
			logger.Error("failed to get products", "error", err)
			return c.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
		}
		return c.Status(fiber.StatusOK).JSON(response)
	}
}
