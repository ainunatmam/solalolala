package services

import (
	"fmt"
	"path/filepath"
	"time"

	"solalolala/entity"
	"solalolala/libraries"
	"solalolala/presentation"
	"solalolala/utilities"

	"github.com/gofiber/fiber/v2"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
	"github.com/qdrant/go-client/qdrant"
)

type jobDescriptionService struct {
	openAiLibrary libraries.OpenAiLibrary
	qdrantLibrary libraries.QdrantLibrary
}

type JobDescriptionService interface {
	Upload(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadRequest) (*presentation.ConsoleFileUploadResponse, error)
	Process(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadProcessRequest) error
	InitCollectionQdrant(ctx *fiber.Ctx) error
}

func NewJobDescriptionService(
	openAiLibrary libraries.OpenAiLibrary,
	qdrantLibrary libraries.QdrantLibrary,
) *jobDescriptionService {
	return &jobDescriptionService{
		openAiLibrary: openAiLibrary,
		qdrantLibrary: qdrantLibrary,
	}
}

func (s *jobDescriptionService) InitCollectionQdrant(ctx *fiber.Ctx) error {
	 err := s.qdrantLibrary.CreateCollection(ctx.Context(), entity.JobDescriptionCollection, &qdrant.VectorParams{
		Size:    1536,
		Distance: qdrant.Distance_Cosine,

	})

	if err != nil {
		fmt.Println("[ERROR] - Create Collection", err)
		return err
	}

	_, err = s.qdrantLibrary.CreateIndex(ctx.Context(), entity.JobDescriptionCollection, "file_uuid", qdrant.FieldType_FieldTypeText)
	if err != nil {
		fmt.Println("[ERROR] - Create Index Qdrant", err)
		return  err
	}

	_, err = s.qdrantLibrary.CreateIndex(ctx.Context(), entity.JobDescriptionCollection, "type", qdrant.FieldType_FieldTypeText)
	if err != nil {
		fmt.Println("[ERROR] - Create Index Qdrant", err)
		return  err
	}

	_, err = s.qdrantLibrary.CreateIndex(ctx.Context(), entity.JobDescriptionCollection, "role", qdrant.FieldType_FieldTypeText)
	if err != nil {
		fmt.Println("[ERROR] - Create Index Qdrant", err)
		return  err
	}
	fmt.Println("[Qdrant] - Create Collection Success")
	return nil
}

func (s *jobDescriptionService) Upload(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadRequest) (*presentation.ConsoleFileUploadResponse, error) {

	_, err := ctx.MultipartForm()
		if err != nil {
			return nil, err
		}

	// store file to local disk
	ext := filepath.Ext(req.File.Filename)
	uuid := utilities.GenerateUUID()
	if err := ctx.SaveFile(req.File, "./uploads/job_description/"+uuid+ext); err != nil {
		return nil, err
	}

	return &presentation.ConsoleFileUploadResponse{
		Uuid: uuid,
	}, nil
}

func (s *jobDescriptionService) Process(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadProcessRequest) error {

	file, err := utilities.ExtractTextFromPdf("./uploads/job_description/"+req.Uuid+".pdf")
	if err != nil {
		return  err
	}
	//olah cv
	chunks := utilities.ChunkText(file, 100)
	var points []*qdrant.PointStruct

	// embed to chat openai
	for index, v := range chunks {
		resp, err := s.openAiLibrary.CreateEmbed(ctx.Context(), openai.EmbeddingNewParams{
			Input: openai.EmbeddingNewParamsInputUnion{
				OfString: param.Opt[string]{Value: v},
			},
			Model: openai.EmbeddingModelTextEmbeddingAda002,
		})
		if err != nil {
			return err
		}
		fmt.Println("[OpenAi Embed Success]")
		
		pointuuid := utilities.GenerateUUID()
		vector := utilities.SlicesFFloat64toFloat32(resp.Data[0].Embedding)

		cleanText := utilities.SanitizeUTF8(v)
		payload := map[string]*qdrant.Value{
			"chunk": {Kind: &qdrant.Value_StringValue{StringValue: cleanText}},
			"chunk_index": {Kind: &qdrant.Value_IntegerValue{IntegerValue: int64(index)}},
			"type": {Kind: &qdrant.Value_StringValue{StringValue: utilities.SanitizeUTF8("job_description")}},
			"file_uuid": {Kind: &qdrant.Value_StringValue{StringValue: req.Uuid}},
			"role": {Kind: &qdrant.Value_StringValue{StringValue: req.Name}},
			"created_at": {Kind: &qdrant.Value_StringValue{StringValue: time.Now().Format("2006-01-02 15:04:05")}},
		}

		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewID(pointuuid),
			Vectors: qdrant.NewVectors(vector...),
			Payload: payload,
		})
	}
	_, err = s.qdrantLibrary.UpsertVector(ctx.Context(), string(entity.JobDescriptionCollection), points)
	if err != nil {
		fmt.Println("error upsert qdrant", err)
		return err
	}
	return nil

}