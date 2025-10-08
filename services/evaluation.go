package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"time"

	"solalolala/entity"
	"solalolala/libraries"
	"solalolala/presentation"
	"solalolala/utilities"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
	"github.com/qdrant/go-client/qdrant"
)

type evaluationService struct {
	asynqClient *asynq.Client
	asnqInspector *asynq.Inspector
	openAiLibrary libraries.OpenAiLibrary
	qdrantLibrary libraries.QdrantLibrary
}

type EvaluationService interface {
	UploadFile(ctx *fiber.Ctx, req presentation.UploadFileRequest) (*presentation.FileUploadResponse, error)
	Queue(ctx context.Context, req presentation.ValuateFileRequest) (*presentation.ValuateFileResponse, error)
	Detail(ctx *fiber.Ctx, id string) (*presentation.ValuateFileResultResponse, error)
	Process(ctx *fiber.Ctx, req *presentation.ValuateFileRequest) (*presentation.ValuateFileResponse, error)
}

func NewEvaluationService(asynqClient *asynq.Client, openApiLibrary libraries.OpenAiLibrary, qdrantLibrary libraries.QdrantLibrary, asnqInspector *asynq.Inspector) *evaluationService {
	return &evaluationService{
		asynqClient:  asynqClient,
		openAiLibrary: openApiLibrary,
		qdrantLibrary: qdrantLibrary,
		asnqInspector: asnqInspector,
	}
}

func (s *evaluationService) UploadFile(ctx *fiber.Ctx, req presentation.UploadFileRequest) (*presentation.FileUploadResponse, error) {
	_, err := ctx.MultipartForm()
		if err != nil {
			return nil, err
		}

	// store file to local disk

	cvExt := filepath.Ext(req.CvFile.Filename)
	cvUuid := utilities.GenerateUUID()
	projectExt := filepath.Ext(req.ProjectReportFile.Filename)
	projectUuid := utilities.GenerateUUID()
	if err := ctx.SaveFile(req.CvFile, "./uploads/cv/"+cvUuid+cvExt); err != nil {
		return nil, err
	}
	if err := ctx.SaveFile(req.ProjectReportFile, "./uploads/project_report/"+projectUuid+projectExt); err != nil {
		return nil, err
	}
	return &presentation.FileUploadResponse{
		CvFileUuid:            cvUuid,
		ProjectReportFileUuid: projectUuid,
	}, nil
}


func (s *evaluationService) Detail(ctx *fiber.Ctx, id string) (*presentation.ValuateFileResultResponse, error) {
	
	// get task info from asynq
	taskInfo, err := s.asnqInspector.GetTaskInfo(entity.TaskEvaluaion, id)
	if err != nil {
		return nil, err
	}

	if taskInfo == nil {
		return nil, fmt.Errorf("task not found")
	}

	return &presentation.ValuateFileResultResponse{
		Id: taskInfo.ID,
		Status: presentation.ValuateFileStatusProcessing,
	}, nil
}

func (s *evaluationService) extractTextFromPdf(path string) (string, error) {

	
	cmd := exec.Command("pdftotext", path, "-")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return string(output), nil
}

func (s *evaluationService) Queue(ctx context.Context, req presentation.ValuateFileRequest) (*presentation.ValuateFileResponse, error) {
	//  Process the file evaluation
	// get file based on uuid
	CvFile, err := s.extractTextFromPdf("./uploads/cv/"+req.CvUuid+".pdf")
	if err != nil {
		return nil, err
	}
	_, err = s.extractTextFromPdf("./uploads/project_report/"+req.ProjectReportUuid+".pdf")
	if err != nil {
		return nil, err
	}

	//olah cv
	chunks := utilities.ChunkText(CvFile, 100)
	var points []*qdrant.PointStruct

	// embed to chat openai
	for _, v := range chunks {
		resp, err := s.openAiLibrary.CreateEmbed(ctx, openai.EmbeddingNewParams{
			Input: openai.EmbeddingNewParamsInputUnion{
				OfString: param.Opt[string]{Value: v},
			},
			Model: openai.EmbeddingModelTextEmbeddingAda002,
		})
		if err != nil {
			return nil, err
		}
		fmt.Println("[Embed Success]")
		
		pointuuid := utilities.GenerateUUID()
		vector := utilities.SlicesFFloat64toFloat32(resp.Data[0].Embedding)

		payload := map[string]*qdrant.Value{
			"chunk": {Kind: &qdrant.Value_StringValue{StringValue: v}},
			"source": {Kind: &qdrant.Value_StringValue{StringValue: "cv"}},
			"file_uuid": {Kind: &qdrant.Value_StringValue{StringValue: req.CvUuid}},
			"created_at": {Kind: &qdrant.Value_StringValue{StringValue: time.Now().Format("2006-01-02 15:04:05")}},
		}

		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewID(pointuuid),
			Vectors: qdrant.NewVectorsMap(map[string]*qdrant.Vector{
                "openai-vector": {Data: vector}, // ganti "cv_docs" dengan nama vector di koleksimu
            }),
			Payload: payload,
		})
	}
	_, err = s.qdrantLibrary.UpsertVector(ctx, "cv_docs", points)
	if err != nil {
		fmt.Println("error upsert qdrant", err)
		return nil, err
	}
	
	// job description
	jdFilter := &qdrant.Filter{
		Must: []*qdrant.Condition{
			{
				ConditionOneOf: &qdrant.Condition_Field{
					Field: &qdrant.FieldCondition{
						Key: "role",
						Match: &qdrant.Match{
							MatchValue: &qdrant.Match_Text{Text: req.JobTitle}, // misalnya "job_001"
						},
					},
				},
			},
		},
	}

	jobCollections, err := s.qdrantLibrary.GetScroll(ctx, entity.JobDescriptionCollection, 5, jdFilter)
	if err != nil {
		fmt.Println("[ERROR] - Qdrant ", err)
		return nil, err
	}

	if len(jobCollections) == 0 {
		fmt.Println("[ERROR] - Job Collections Not Found")
		return nil, fmt.Errorf("job not found")
	}


	// get rubic
	Rubricfilter := &qdrant.Filter{
		Must: []*qdrant.Condition{
			{
				ConditionOneOf: &qdrant.Condition_Field{
					Field: &qdrant.FieldCondition{
						Key: "ref_file_uuid",
						Match: &qdrant.Match{
							MatchValue: &qdrant.Match_Text{Text: jobCollections[0].Payload["file_uuid"].GetStringValue()}, // misalnya "job_001"
						},
					},
				},
			},
		},
	}
	rubricRes, err := s.qdrantLibrary.GetScroll(ctx, entity.RubricCollection, 10, Rubricfilter)
	if err != nil {
		fmt.Println("[ERROR] - Get Rubric ", err)
		return nil, err
	}

	if len(rubricRes) == 0 {
		fmt.Println("[ERROR] - Rubric Not Found")
		return nil, fmt.Errorf("rubric not found")
	}

	_ = s.BuildLLMpayload(rubricRes, jobCollections)

	return nil, nil
}

func (s *evaluationService) BuildLLMpayload(rubricRes []*qdrant.RetrievedPoint, jobCollections []*qdrant.RetrievedPoint) *entity.EvaluationLLMPayload {
	result := &entity.EvaluationLLMPayload{}

	// --- Sort jobCollections berdasarkan urutan chunk ---
	sort.SliceStable(jobCollections, func(i, j int) bool {
		ci := jobCollections[i].Payload["chunk_index"].GetIntegerValue()
		cj := jobCollections[j].Payload["chunk_index"].GetIntegerValue()
		return ci < cj
	})

	for _, job := range jobCollections {
		result.JobDescriptionChunks = append(result.JobDescriptionChunks, job.Payload["description"].GetStringValue())
	}

	// --- Sort rubricRes berdasarkan urutan chunk atau nama rubric ---
	sort.SliceStable(rubricRes, func(i, j int) bool {
		ri := rubricRes[i].Payload["chunk_index"].GetIntegerValue()
		rj := rubricRes[j].Payload["chunk_index"].GetIntegerValue()
		// kalau tidak punya index, fallback ke nama
		if ri == 0 && rj == 0 {
			return rubricRes[i].Payload["name"].GetStringValue() < rubricRes[j].Payload["name"].GetStringValue()
		}
		return ri < rj
	})

	for _, rubric := range rubricRes {
		result.RubricChunks = append(result.RubricChunks,  rubric.Payload["chunk"].GetStringValue())
	}

	return result
}

func (s *evaluationService) Process(ctx *fiber.Ctx, req *presentation.ValuateFileRequest) (*presentation.ValuateFileResponse, error) {
	payloadBytes, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	
	taskInfo, err:= s.asynqClient.Enqueue(asynq.NewTask(entity.TaskEvaluaion, payloadBytes))
	if err != nil {
		fmt.Println("error enqueue task", err)
		return nil, err
	}
	fmt.Println("task enqueued", taskInfo.ID)

	return &presentation.ValuateFileResponse{
		Id: taskInfo.ID,
		Status: presentation.ValuateFileStatusQueued,
	}, nil
}