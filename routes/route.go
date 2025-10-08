package routes

import (
	"solalolala/libraries"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

type router struct {
	app  *fiber.App
	asynqRoute *asynq.ServeMux
	asynqClient *asynq.Client
	asynqInspector *asynq.Inspector
	openAiLibrary libraries.OpenAiLibrary
	qdrantLibrary libraries.QdrantLibrary
}

func NewRouter(
	app *fiber.App,
	asynqRoute *asynq.ServeMux,
) *router {

	return &router{
		app:app,
		asynqRoute: asynqRoute,
		asynqClient: libraries.NewAsynqClient(),
		openAiLibrary: libraries.NewOpenAIClient(),
		qdrantLibrary: libraries.NewQdrantClient(),
		asynqInspector: libraries.NewAsynqInspector(),
	}
}
