package libraries

import (
	"log"

	"github.com/hibiken/asynq"
)

type asynqInspector struct {
	client *asynq.Inspector
}

func NewAsynqInspector() *asynq.Inspector {
	client := asynq.NewInspector(asynq.RedisClientOpt{Addr: "localhost:6379"})
	log.Println("Asynq Inspector started...")
	return client
}

func (a *asynqInspector) Client() *asynq.Inspector {
	return a.client
}

func (a *asynqInspector) GetTaskInfo(queue string, id string) (*asynq.TaskInfo, error) {
	return a.client.GetTaskInfo(queue, id)
}