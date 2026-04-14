package handlers

import (
	"basicgo/internal/model"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) CreateReceipt(c *fiber.Ctx) error {
	req := model.CreateReceiptRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if err := h.validator.Struct(req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	receipt, err := h.receiptRepo.CreateReceipt(req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(receipt)
}

func (h *Handler) GetReceipt(c *fiber.Ctx) error {
	id, err := parseIDParam(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	receipt, err := h.receiptRepo.GetReceiptByID(id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(receipt)
}
