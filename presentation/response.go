package presentation

type ResponseBase struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func (ResponseBase) Failed(status int, message string) ResponseBase {
	return ResponseBase{
		Message: message,
	}
}

func (ResponseBase) Success(message string, data interface{}) ResponseBase {
	return ResponseBase{
		Message: message,
		Data:    data,
	}
}

type FileUploadResponse struct {
	CvFileUuid            string `json:"cv_file_uuid"`
	ProjectReportFileUuid string `json:"project_report_file_uuid"`
}

type ValuateFileStatus string

const (
	ValuateFileStatusQueued     ValuateFileStatus = "queued"
	ValuateFileStatusProcessing ValuateFileStatus = "processing"
	ValuateFileStatusCompleted  ValuateFileStatus = "completed"
)

type ValuateFileResponse struct {
	Id     string            `json:"id"`
	Status ValuateFileStatus `json:"status"`
}

type ValuateFileResultResponse struct {
	Id     string            `json:"id"`
	Status ValuateFileStatus `json:"status"`
	Data   interface{}       `json:"data"`
}

type ConsoleFileUploadResponse struct {
	Uuid string `json:"uuid"`
}