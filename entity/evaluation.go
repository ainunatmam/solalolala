package entity

type EvaluationLLMPayload struct {
	JobDescriptionChunks []string `json:"job_description_chunks"`
	RubricChunks         []string `json:"rubrics"`
	CVChunks             []string `json:"cv_chunks"`
}
