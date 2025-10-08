package entity

const (
	JobDescriptionCollection = "job_description"
)

type JobDescriptionRequest struct {
	JdFile string `json:"job_description"`
}