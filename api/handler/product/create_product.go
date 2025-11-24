package product_handler

import (
	"fmt"
	"go-fiber-api/api/service/product/command"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/mehdihadeli/go-mediatr"
)

type CreateResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func CreateProduct(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		request := command.CreateRequest{}

		if err := c.BodyParser(&request); err != nil {
			logger.Error("Failed to parse create product request", "error", err)
			return c.Status(fiber.StatusBadRequest).SendString("Invalid request body")
		}

		fmt.Println(request)

		response := CreateResponse{}
		model := command.CreateRequest{
			Name:        request.Name,
			Description: request.Description,
			Price:       request.Price,
		}

		result, err := mediatr.Send[command.CreateRequest, *command.CreateResult](c.Context(), model)

		if err != nil {
			logger.Error("failed to create product", "error", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Internal Server Error",
			})
		}

		response.Success = result.Success
		response.Message = "Product created successfully"
		response.Data = map[string]interface{}{
			"name":        result.Name,
			"description": result.Description,
			"price":       result.Price,
		}

		return c.Status(fiber.StatusOK).JSON(response)
	}
}
