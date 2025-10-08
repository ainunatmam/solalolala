package bootstrap

import (
	"log"

	"github.com/hibiken/asynq"
)

func (b *bootstrap) NewAsynqWorker(asynqMux *asynq.ServeMux) (error) {
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: "localhost:6379"},
		asynq.Config{
			Concurrency: 5,
			
		},
	)

	log.Println("Worker started...")
	if err := srv.Run(asynqMux); err != nil {
		log.Fatalf("Worker error: %v", err)
		return  err
	}
	return nil
}