package handlers

import (
	"solalolala/presentation"
	"solalolala/services"

	"github.com/gofiber/fiber/v2"
)

func NewJobDescriptionHandler(jobDescriptionService services.JobDescriptionService) *jobDescriptionHandler {
	return &jobDescriptionHandler{
		jobDescriptionService: jobDescriptionService,
	}
}

type jobDescriptionHandler struct {
	jobDescriptionService services.JobDescriptionService
}

func (h *jobDescriptionHandler) Upload(ctx *fiber.Ctx) error {
	file, err := ctx.FormFile("file")
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "file is required",
		})
	}

	req := presentation.ConsoleFileUploadRequest{
		File: file,
	}

	resp, err := h.jobDescriptionService.Upload(ctx, &req)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(presentation.ResponseBase{}.Success("Success", resp))
}

func (h *jobDescriptionHandler) InitCollection(ctx *fiber.Ctx) error {
	err := h.jobDescriptionService.InitCollectionQdrant(ctx)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(presentation.ResponseBase{}.Failed(500, "Failed to initialize collection"))
	}
	return ctx.Status(fiber.StatusOK).JSON(presentation.ResponseBase{}.Success("Success", nil))
}

func (h *jobDescriptionHandler) Process(ctx *fiber.Ctx) error {
	var req presentation.ConsoleFileUploadProcessRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(presentation.ResponseBase{}.Failed(400, "Invalid request"))
	}

	err := h.jobDescriptionService.Process(ctx, &req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(presentation.ResponseBase{}.Failed(500, "Failed to process file"))
	}
	return ctx.Status(fiber.StatusOK).JSON(presentation.ResponseBase{}.Success("Success", nil))
}