package routes

import (
	"solalolala/entity"
	"solalolala/handlers"
	"solalolala/services"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

func (r *router) AsynqRoute(app *fiber.App) *asynq.ServeMux {
	evaluationService := services.NewEvaluationService(r.asynqClient, r.openAiLibrary, r.qdrantLibrary, r.asynqInspector)
	asynqHandler := handlers.NewAsynqHandler(evaluationService)
	r.asynqRoute.HandleFunc(entity.TaskEvaluaion, asynqHandler.Queue)

	return r.asynqRoute
}