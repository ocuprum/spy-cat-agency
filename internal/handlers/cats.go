package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/ocuprum/spy-cat-agency/internal/models"
	"github.com/ocuprum/spy-cat-agency/internal/services"
	"github.com/ocuprum/spy-cat-agency/pkg/catapi"
	"github.com/ocuprum/spy-cat-agency/pkg/validator"
)

type CatsHandler struct {
	log       *slog.Logger
	validator *validator.Validator
	svc       *services.CatsService
}

func NewCatsHandler(log *slog.Logger, validator *validator.Validator, svc *services.CatsService) *CatsHandler {
	return &CatsHandler{
		log:       log.With(slog.String("component", "cats-handler")),
		validator: validator,
		svc:       svc,
	}
}

func (h *CatsHandler) Register(router fiber.Router) {
	cats := router.Group("cats")

	cats.Get("/:id", h.get)
	cats.Get("", h.paginate)
	cats.Post("", h.create)
	cats.Patch("/:id", h.updateSalary)
	cats.Delete("/", h.remove)
}

func (h *CatsHandler) get(ctx *fiber.Ctx) error {
	idString := ctx.Params("id")

	id, err := uuid.Parse(idString)
	if err != nil {
		h.log.Error("parsing UUID failed", slog.String("id_param", idString), slog.Any("error", err))

		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid UUID",
		})
	}

	cat, err := h.svc.Get(ctx.UserContext(), id)
	if err != nil {
		h.log.Error("get cat failed", slog.Any("error", err))

		if errors.Is(err, services.ErrRecordNotFound) {
			return responseWithError(ctx, http.StatusNotFound, "record not found")
		}

		return responseWithError(ctx, http.StatusInternalServerError, "get cat failed")
	}

	return ctx.Status(http.StatusOK).JSON(cat)
}

func (h *CatsHandler) paginate(ctx *fiber.Ctx) error {
	params := models.GetCatsParams{
		Limit:  -1,
		Offset: 0,
	}

	if err := ctx.QueryParser(&params); err != nil {
		return responseWithError(ctx, fiber.StatusBadRequest, "error parsing query params")
	}

	if err := h.validator.ValidateStruct(params); err != nil {
		return responseWithError(ctx, fiber.StatusUnprocessableEntity, "error validating query params")
	}

	cats, err := h.svc.Paginate(ctx.Context(), params.Limit, params.Offset)
	if err != nil {
		return responseWithError(ctx, http.StatusInternalServerError, "error getting users")
	}

	return ctx.Status(fiber.StatusOK).JSON(models.CatsResponse{
		Cats: cats,
	})
}

func (h *CatsHandler) create(ctx *fiber.Ctx) error {
	req, statusCode, errMsg, err := parseAndValidateRequest[models.CreateCatRequest](h.validator, ctx)
	if err != nil {
		h.log.Error("parsing/validating request failed", slog.Any("error", err))

		return responseWithError(ctx, statusCode, errMsg)
	}

	if !catapi.IsValidBreed(req.Breed) {
		h.log.Error("invalid breed", slog.Any("error", err))

		return responseWithError(ctx, http.StatusBadRequest, "invalid breed")
	}

	cat, err := h.svc.Create(ctx.UserContext(), req.Name, req.YearsExperience, req.Breed, req.Salary)
	if err != nil {
		h.log.Error("creating cat failed", slog.Any("error", err))

		return responseWithError(ctx, http.StatusInternalServerError, "creating cat failed")
	}

	return ctx.Status(http.StatusOK).JSON(cat)
}

func (h *CatsHandler) updateSalary(ctx *fiber.Ctx) error {
	idString := ctx.Params("id")

	id, err := uuid.Parse(idString)
	if err != nil {
		h.log.Error("parsing UUID failed", slog.String("id_param", idString), slog.Any("error", err))

		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid UUID",
		})
	}

	req, statusCode, errMsg, err := parseAndValidateRequest[models.UpdateCatsSalaryRequest](h.validator, ctx)
	if err != nil {
		h.log.Error("parsing/validating request failed", slog.Any("error", err))

		return responseWithError(ctx, statusCode, errMsg)
	}

	if err := h.svc.UpdateSalary(ctx.UserContext(), id, req.Salary); err != nil {
		h.log.Error("updating cats salary failed", slog.Any("error", err))

		return responseWithError(ctx, http.StatusInternalServerError, "updating cats salary failed")
	}

	return ctx.SendStatus(http.StatusOK)
}

func (h *CatsHandler) remove(ctx *fiber.Ctx) error {
	req, statusCode, errMsg, err := parseAndValidateRequest[models.RemoveCatsRequest](h.validator, ctx)
	if err != nil {
		h.log.Error("parsing/validating request failed", slog.Any("error", err))

		return responseWithError(ctx, statusCode, errMsg)
	}

	if err := h.svc.Remove(ctx.UserContext(), req.IDs); err != nil {
		h.log.Error("deleting cat(s) failed", slog.Any("error", err))

		return responseWithError(ctx, http.StatusInternalServerError, "deleting cat(s) failed")
	}

	return ctx.SendStatus(http.StatusOK)
}
