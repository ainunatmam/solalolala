package services

import (
	"encoding/json"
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

type rubricService struct {
	openAiLibrary libraries.OpenAiLibrary
	qdrantLibrary libraries.QdrantLibrary
}

type RubricService interface {
	Upload(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadRequest) (*presentation.ConsoleFileUploadResponse, error)
	Process(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadProcessRequest) error
	InitCollectionQdrant(ctx *fiber.Ctx) error
}

func NewRubricService(
	openAiLibrary libraries.OpenAiLibrary,
	qdrantLibrary libraries.QdrantLibrary,
) *rubricService {
	return &rubricService{
		openAiLibrary: openAiLibrary,
		qdrantLibrary: qdrantLibrary,
	}
}

func (s *rubricService) InitCollectionQdrant(ctx *fiber.Ctx) error {
	 err := s.qdrantLibrary.CreateCollection(ctx.Context(), entity.RubricCollection, &qdrant.VectorParams{
		Size:    1536,
		Distance: qdrant.Distance_Cosine,

	})

	if err != nil {
		fmt.Println("[ERROR] - Create Collection", err)
		return err
	}

	_, err = s.qdrantLibrary.CreateIndex(ctx.Context(), entity.RubricCollection, "ref_file_uuid", qdrant.FieldType_FieldTypeText)
	if err != nil {
		fmt.Println("[ERROR] - Create Index Qdrant", err)
		return  err
	}

	_, err = s.qdrantLibrary.CreateIndex(ctx.Context(), entity.RubricCollection, "role", qdrant.FieldType_FieldTypeText)
	if err != nil {
		fmt.Println("[ERROR] - Create Index Qdrant", err)
		return  err
	}
	fmt.Println("[Qdrant] - Create Collection Success")
	return nil
}

func (s *rubricService) Upload(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadRequest) (*presentation.ConsoleFileUploadResponse, error) {

	_, err := ctx.MultipartForm()
		if err != nil {
			return nil, err
		}

	// store file to local disk
	ext := filepath.Ext(req.File.Filename)
	uuid := utilities.GenerateUUID()
	if err := ctx.SaveFile(req.File, "./uploads/rubric/"+uuid+ext); err != nil {
		return nil, err
	}

	return &presentation.ConsoleFileUploadResponse{
		Uuid: uuid,
	}, nil
}

func (s *rubricService) Process(ctx *fiber.Ctx, req *presentation.ConsoleFileUploadProcessRequest) error {
	fmt.Println("Processing Rubric for:", req.Name, "with file UUID:", req.Uuid)
	file, err := utilities.ExtractTextFromPdf("./uploads/rubric/"+req.Uuid+".pdf")
	if err != nil {
		return  err
	}
	fmt.Println("Extracted Text Length:")

	defer func(){
		if err != nil {
			fmt.Println("error processing rubric:", err)
		}
	} ()
	//olah cv
	chunks := utilities.ChunkText(file, 100)
	var points []*qdrant.PointStruct

	// nomalize
	var nomalizeChunk  []*entity.NormalizedRubric
	for _, v := range chunks {
		norm, err := s.nomalizeChunk(ctx, v)
		if err != nil {
			fmt.Println("error normalizing chunk:", err)
			return err
		}
		nomalizeChunk = append(nomalizeChunk, norm)

	}
	fmt.Println("Normalized Chunks:", nomalizeChunk)
	// embed to chat openai
	for _, v := range nomalizeChunk {
		for _, rubric := range v.Rubrics {
			embedText := fmt.Sprintf(
			"Rubric: %s. Description: %s. Weight: %.2f%%.",
			rubric.Category,
			rubric.Description,
			rubric.Weight,
		)
			resp, err := s.openAiLibrary.CreateEmbed(ctx.Context(), openai.EmbeddingNewParams{
				Input: openai.EmbeddingNewParamsInputUnion{
					OfString: param.Opt[string]{Value: embedText},
				},
				Model: openai.EmbeddingModelTextEmbeddingAda002,
			})
			if err != nil {
				return err
			}
			fmt.Println("[OpenAi Embed Success]")
			
			for _, embed := range resp.Data {
				pointuuid := utilities.GenerateUUID()
				vector := utilities.SlicesFFloat64toFloat32(embed.Embedding)
				cleanText := utilities.SanitizeUTF8(embedText)

				weight := int64(rubric.Weight) // kalau Weight float32/float64
				if weight == 0 {
					weight = 1 // default minimal
				}

				levels := ""
				if len(rubric.Levels) > 0 {
					levels = rubric.SummaryLevelString()
				} else {
					levels = "no_levels"
				}

				payload := map[string]*qdrant.Value{
					"text":          {Kind: &qdrant.Value_StringValue{StringValue: cleanText}},
					"type":          {Kind: &qdrant.Value_StringValue{StringValue: "rubric"}},
					"ref_file_uuid": {Kind: &qdrant.Value_StringValue{StringValue: req.RefUuid}},
					"role":          {Kind: &qdrant.Value_StringValue{StringValue: req.Name}},
					"weight":        {Kind: &qdrant.Value_IntegerValue{IntegerValue: weight}},
					"levels":        {Kind: &qdrant.Value_StringValue{StringValue: levels}},
					"created_at":    {Kind: &qdrant.Value_StringValue{StringValue: time.Now().Format("2006-01-02 15:04:05")}},
				}

				points = append(points, &qdrant.PointStruct{
					Id:      qdrant.NewID(pointuuid),
					Vectors: qdrant.NewVectors(vector...),
					Payload: payload,
				})
			}
		}
	}
	_, err = s.qdrantLibrary.UpsertVector(ctx.Context(), string(entity.RubricCollection), points)
	if err != nil {
		fmt.Println("error upsert qdrant", err)
		return err
	}
	return nil

}

func (s *rubricService) nomalizeChunk(ctx *fiber.Ctx, text string) (*entity.NormalizedRubric, error) {
	prompt := fmt.Sprintf(`
You are a rubric normalization assistant.

The following text is an unstructured fragment of an evaluation rubric.  
Your task:
1. Identify each rubric category (e.g., "Technical Skills Match", "Experience Level", "Code Quality & Structure", etc.).
2. Extract the weight (percentage) if mentioned.
3. Extract the category description.
4. Extract all scoring levels (1–5) and their descriptions.
5. Output a **clean, minimal JSON** with no extra explanation or commentary.

JSON schema example:
{
  "rubrics": [
    {
      "category": "Technical Skills Match",
      "weight": 40,
      "description": "Alignment with job requirements (backend, databases, APIs, cloud, AI/LLM).",
      "levels": [
        {"level": 1, "description": "Irrelevant skills"},
        {"level": 2, "description": "Few overlaps"},
        {"level": 3, "description": "Partial match"},
        {"level": 4, "description": "Strong match"},
        {"level": 5, "description": "Excellent match + AI/LLM exposure"}
      ]
    }
  ]
}

Return **only valid JSON**, no markdown or natural text.

Here is the input chunk:
---
%s
---
`, text)

	resp, err := s.openAiLibrary.CreateChatCompletion(
		ctx.Context(),
		openai.CompletionNewParams{
			Model: "gpt-4o-mini",
			Prompt: openai.CompletionNewParamsPromptUnion{
				OfString: param.Opt[string]{Value: prompt},
			},
			Temperature: openai.Float(0.2),
			MaxTokens:   openai.Int(800),	
			
		},
	)
	fmt.Println("OpenAI Response:", resp)
	if err != nil {
		return nil, fmt.Errorf("error call OpenAI: %w", err)
	}

	output := resp.Choices[0].Text

	var normalized entity.NormalizedRubric
	if err := json.Unmarshal([]byte(output), &normalized); err != nil {
		return nil, fmt.Errorf("error parsing JSON from AI: %w\nOutput: %s", err, output)
	}

	return &normalized, nil
}