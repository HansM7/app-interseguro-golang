package handlers

import (
	"go-api/services"
	"github.com/gofiber/fiber/v2"
)

type MatrixRequest struct {
	Matrix [][]float64 `json:"matrix"`
}

func QRHandler(c *fiber.Ctx) error {
	var req MatrixRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "body inválido"})
	}

	if len(req.Matrix) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "la matriz no puede estar vacía"})
	}

	resultado := services.FactorizarQR(req.Matrix)

	return c.JSON(resultado)
}