package libraries

import (
	"context"
	"fmt"
	"os"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

type openAiLibrary struct {
	client *openai.Client
}


type OpenAiLibrary interface {
	Client() *openai.Client
	CreateEmbed(ctx context.Context, param openai.EmbeddingNewParams) (*openai.CreateEmbeddingResponse, error)
	CreateChatCompletion(ctx context.Context, body openai.CompletionNewParams, opts ...option.RequestOption) (*openai.Completion, error)
}

func NewOpenAIClient() OpenAiLibrary {
	fmt.Println("init openai", os.Getenv("OPENAI_API_KEY"))
	options := []option.RequestOption{}
	options = append(options, option.WithAPIKey(os.Getenv("OPENAI_API_KEY")))
	client := openai.NewClient(options...)
	return &openAiLibrary{
		client: &client,
	}
}

func (o *openAiLibrary) Client() *openai.Client {
	return o.client
}

func (o *openAiLibrary) CreateEmbed(ctx context.Context, param  openai.EmbeddingNewParams ) (*openai.CreateEmbeddingResponse, error) {
	return o.client.Embeddings.New(ctx, param)
}

func (o *openAiLibrary) CreateChatCompletion(ctx context.Context, body openai.CompletionNewParams, opts ...option.RequestOption) (*openai.Completion, error) {
	return o.client.Completions.New(ctx, body, opts...)
}