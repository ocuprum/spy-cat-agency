package handlers

import "github.com/gofiber/fiber/v2"

type MetaHandler struct{}

func NewMetaHandler() *MetaHandler {
	return &MetaHandler{}
}

func (h *MetaHandler) Register(router fiber.Router) {
	meta := router.Group("meta")

	meta.Get("health", h.health)
}

func (h *MetaHandler) health(ctx *fiber.Ctx) error {
	return ctx.SendStatus(fiber.StatusOK)
}
