package routes

import (
	"solalolala/handlers"
	"solalolala/services"
)


func (r *router) Api() {
	list := r.app.Group("/api")

	// list.Get("/", func(c *fiber.Ctx) error {
	// 	return c.SendString("Ohayou")
	// })

	// init service
	evaluationService := services.NewEvaluationService(r.asynqClient, r.openAiLibrary, r.qdrantLibrary, r.asynqInspector)
	jobDescService := services.NewJobDescriptionService(r.openAiLibrary, r.qdrantLibrary)
	rubricService := services.NewRubricService(r.openAiLibrary, r.qdrantLibrary)

	// init handler
	evaluationHandler := handlers.NewEvaluationHandler(evaluationService)
	jobDescHandler := handlers.NewJobDescriptionHandler(jobDescService)
	rubricHandler := handlers.NewRubricHandler(rubricService)
	
	list.Post("/upload", evaluationHandler.UploadFile)
	list.Post("/evaluate", evaluationHandler.TriggerEvaluation)
	list.Get("/result/:id", evaluationHandler.Result)

	// console group
	console := list.Group("/console")
	console.Post("job-description/upload", jobDescHandler.Upload)
	console.Post("job-description/proccess", jobDescHandler.Process)
	console.Get("job-description/init-collection", jobDescHandler.InitCollection)

	console.Post("rubric/upload", rubricHandler.Upload)
	console.Post("rubric/proccess", rubricHandler.Process)
	console.Get("rubric/init-collection", rubricHandler.InitCollection)

}
