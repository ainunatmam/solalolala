package handlers

import (
	"context"
	"encoding/json"

	"solalolala/presentation"
	"solalolala/services"

	"github.com/hibiken/asynq"
)

func NewAsynqHandler(evaluationService services.EvaluationService) *AsyncHandler {
	return &AsyncHandler{
		evaluationService: evaluationService,
	}
}

type AsyncHandler struct {
	evaluationService services.EvaluationService
}

func (h *AsyncHandler) Queue(ctx context.Context, task *asynq.Task) error {
	var payload presentation.ValuateFileRequest
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return err
	}

	_, err = h.evaluationService.Queue(ctx, payload)
	if err != nil {
		return err
	}
	return nil
}
