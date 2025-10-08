package main

import (
	bootstrap "solalolala/bootsrap"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

func main() {
	app := fiber.New()
	asynqMux := asynq.NewServeMux()
	err := bootstrap.NewBootstrap(app, asynqMux).Run()
	if err != nil {
		panic(err)
	}
}
