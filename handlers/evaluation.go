package handlers

import (
	"solalolala/presentation"
	"solalolala/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func NewEvaluationHandler(evaluationService services.EvaluationService) *EvaluationHandler {
	return &EvaluationHandler{
		evaluationService: evaluationService,
		
	}
}

type EvaluationHandler struct {
	evaluationService services.EvaluationService
}

func (h *EvaluationHandler) UploadFile(c *fiber.Ctx) error {
	// validate request
	cvFile, err := c.FormFile("cv_file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cv_file is required",
		})
	}

	projectFile, err := c.FormFile("project_report_file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "project_report_file is required",
		})
	}

	req := presentation.UploadFileRequest{
		CvFile:            cvFile,
		ProjectReportFile: projectFile,
	}

	upload, err := h.evaluationService.UploadFile(c, req)
	if err != nil {
		return c.Status(400).JSON(presentation.ResponseBase{}.Failed(400, err.Error()))
	}
	return c.Status(200).JSON(presentation.ResponseBase{}.Success("Success", upload))
}

func (h *EvaluationHandler) TriggerEvaluation(c *fiber.Ctx) error {
	// implement trigger evaluation logic
	req := new(presentation.ValuateFileRequest)
	err := c.BodyParser(req)
	if err != nil {
		return c.Status(400).JSON(presentation.ResponseBase{}.Failed(400, "Bad Request"))
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		return c.Status(400).JSON(presentation.ResponseBase{}.Failed(400, "Bad Request"))
	}

	resp, err := h.evaluationService.Process(c, req)
	if err != nil {
		return c.Status(400).JSON(presentation.ResponseBase{}.Failed(400, err.Error()))
	}
	return c.Status(200).JSON(presentation.ResponseBase{}.Success("Success", resp))
}

func (h *EvaluationHandler) Result(c *fiber.Ctx) error {
	id := c.Params("id")
	resp, err := h.evaluationService.Detail(c, id)
	if err != nil {
		return c.Status(400).JSON(presentation.ResponseBase{}.Failed(400, err.Error()))
	}
	return c.Status(200).JSON(presentation.ResponseBase{}.Success("Success", resp))
}