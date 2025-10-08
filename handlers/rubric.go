package handlers

import (
	"solalolala/presentation"
	"solalolala/services"

	"github.com/gofiber/fiber/v2"
)

func NewRubricHandler(rubricService services.RubricService) *rubricHandler {
	return &rubricHandler{
		rubricService: rubricService,
	}
}

type rubricHandler struct {
	rubricService services.RubricService
}

func (h *rubricHandler) Upload(ctx *fiber.Ctx) error {
	file, err := ctx.FormFile("file")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "file is required",
		})
	}

	req := presentation.ConsoleFileUploadRequest{
		File: file,
	}

	resp, err := h.rubricService.Upload(ctx, &req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(presentation.ResponseBase{}.Success("Success", resp))
}

func (h *rubricHandler) InitCollection(ctx *fiber.Ctx) error {
	err := h.rubricService.InitCollectionQdrant(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(presentation.ResponseBase{}.Failed(500, "Failed to initialize collection"))
	}
	return ctx.Status(fiber.StatusOK).JSON(presentation.ResponseBase{}.Success("Success", nil))
}

func (h *rubricHandler) Process(ctx *fiber.Ctx) error {
	var req presentation.ConsoleFileUploadProcessRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(presentation.ResponseBase{}.Failed(400, "Invalid request"))
	}

	err := h.rubricService.Process(ctx, &req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(presentation.ResponseBase{}.Failed(500, "Failed to process file"))
	}
	return ctx.Status(fiber.StatusOK).JSON(presentation.ResponseBase{}.Success("Success", nil))
}