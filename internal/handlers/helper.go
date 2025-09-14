package handlers

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ocuprum/spy-cat-agency/pkg/validator"
)

func parseAndValidateRequest[T any](validator *validator.Validator, ctx *fiber.Ctx) (*T, int, string, error) {
	var req T

	if err := ctx.BodyParser(&req); err != nil {
		return nil, fiber.StatusBadRequest, "error parsing request", err
	}

	if err := validator.ValidateStruct(req); err != nil {
		return nil, fiber.StatusUnprocessableEntity, "error validating request", err
	}

	return &req, 0, "", nil
}

func responseWithError(ctx *fiber.Ctx, statusCode int, errMsg string) error {
	return ctx.Status(statusCode).JSON(fiber.Map{
		"error": errMsg,
	})
}
