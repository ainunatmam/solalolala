package presentation

import "mime/multipart"

type UploadFileRequest struct {
	CvFile            *multipart.FileHeader `form:"cv_file"`
	ProjectReportFile *multipart.FileHeader `form:"project_report_file"`
}

type ValuateFileRequest struct {
	JobTitle          string `validate:"required" json:"job_title"`
	CvUuid            string `validate:"required" json:"cv_uuid"`
	ProjectReportUuid string `validate:"required" json:"project_report_uuid"`
}

type ConsoleFileUploadRequest struct {
	File *multipart.FileHeader `validate:"required" json:"file"`
}


type ConsoleFileUploadProcessRequest struct {
	Name string `validate:"required" json:"name"`
	Uuid string `validate:"required" json:"uuid"`
	RefUuid string `json:"ref_uuid"`
}