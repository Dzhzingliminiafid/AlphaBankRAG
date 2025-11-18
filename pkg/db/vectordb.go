package db

import (
	"context"
)

type Document struct {
	ID       string
	Metadata map[string]interface{}
}

type VectorDatabase interface {
	InsertDocument(ctx context.Context, content string, embedding []float32) error
	QueryRelevantDocuments(ctx context.Context, embedding []float32, backend string) ([]Document, error)
	SaveEmbeddings(ctx context.Context, docID string, embedding []float32, metadata map[string]interface{}) error
	Close()
}
