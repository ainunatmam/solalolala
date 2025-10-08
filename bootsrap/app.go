package bootstrap

import (
	"solalolala/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
	"github.com/joho/godotenv"
)

type bootstrap struct {
	c   *fiber.App
	asynqMux *asynq.ServeMux
}

func NewBootstrap(c *fiber.App, asynqMux *asynq.ServeMux) *bootstrap {
	return &bootstrap{
		c:       c,
		asynqMux: asynqMux,
	}
}

func (b *bootstrap) Run() error {

	// load env
	err := godotenv.Load()
	if err != nil {
		return err
	}
	
	//init route
	router := routes.NewRouter(b.c, b.asynqMux)
	router.Api()

	// init asynq worker
	go func() {
		err := b.NewAsynqWorker(router.AsynqRoute(b.c))
		if err != nil {
			return
		}
	}()

	b.c.Listen(":3000")
	return nil
}