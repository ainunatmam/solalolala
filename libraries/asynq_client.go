package libraries

import (
	"log"

	"github.com/hibiken/asynq"
)

type asynqClient struct {
	client *asynq.Client
}

func NewAsynqClient() *asynq.Client {
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: "localhost:6379"})
	log.Println("Asynq Client started...")
	return client
}

func (a *asynqClient) Client() *asynq.Client {
	return a.client
}

func (a *asynqClient) Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	return a.client.Enqueue(task, opts...)
}