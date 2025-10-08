package libraries

import (
	"context"
	"fmt"
	"os"

	"github.com/qdrant/go-client/qdrant"
)

type qdrantLibrary struct {
	client *qdrant.Client
}

type QdrantLibrary interface {
	CreateCollection(ctx context.Context, collectionName string, param *qdrant.VectorParams) error
	UpsertVector(ctx context.Context, collectionName string, points []*qdrant.PointStruct) (*qdrant.UpdateResult, error)
	GetScroll(ctx context.Context, collection string, limit uint32, filter *qdrant.Filter) ([]*qdrant.RetrievedPoint, error)	
	CreateIndex(ctx context.Context, collectionName string, fieldName string, fieldType qdrant.FieldType) (*qdrant.UpdateResult, error)
	QueryPoints(ctx context.Context, query *qdrant.QueryPoints) ([]*qdrant.ScoredPoint, error)
}

func NewQdrantClient() *qdrantLibrary {
	// qdrantPort, _ := strconv.Atoi(os.Getenv("QDRANT_PORT"))
	client, err := qdrant.NewClient(&qdrant.Config{
		Host:   os.Getenv("QDRANT_HOST"),
		// Port:   qdrantPort,
		APIKey: os.Getenv("QDRANT_API_KEY"),
		UseTLS: true,
		Cloud:  true,
		// TLSConfig: &tls.Config{...},
		// GrpcOptions: []grpc.DialOption{},
	})
	if err != nil {
		fmt.Println("error init qdrant", err)
		return nil
	}
	return &qdrantLibrary{
		client: client,
	}
}

func (q *qdrantLibrary) Client() *qdrant.Client {
	return q.client
}


func (q *qdrantLibrary) CreateCollection(ctx context.Context, collectionName string, param *qdrant.VectorParams) error {
	err := q.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: qdrant.NewVectorsConfig(param),
	})
	return err
}

func (q *qdrantLibrary) UpsertVector(ctx context.Context, collectionName string, points []*qdrant.PointStruct) (*qdrant.UpdateResult, error) {
	wait := true
	operationInfo, err := q.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collectionName,
		Points:         points,
		Wait: 		&wait,
	})
	return operationInfo, err
}

func (q *qdrantLibrary) GetScroll(ctx context.Context, collection string, limit uint32, filter *qdrant.Filter) ([]*qdrant.RetrievedPoint, error) {
	
	scroll, err := q.client.Scroll(ctx, &qdrant.ScrollPoints{
		CollectionName: collection,
		Limit:          &limit,
		Filter: 		filter,
		WithVectors:   &qdrant.WithVectorsSelector{
			SelectorOptions: &qdrant.WithVectorsSelector_Enable{
				Enable: true,
			},
		},
	})

	if err != nil {
		return nil, err
	}
	return scroll, nil
}

func (q *qdrantLibrary) CreateIndex(ctx context.Context, collectionName string, fieldName string, fieldType qdrant.FieldType) (*qdrant.UpdateResult, error)  {
	result, err := q.client.CreateFieldIndex(ctx, &qdrant.CreateFieldIndexCollection{
		CollectionName: collectionName,
		FieldName:      fieldName,
		FieldType:     &fieldType,
	})
	return result, err
}

func (q *qdrantLibrary) QueryPoints(ctx context.Context, query *qdrant.QueryPoints) ([]*qdrant.ScoredPoint, error) {
	result, err := q.client.Query(ctx, query)
	return result, err
}
