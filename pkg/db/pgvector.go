package db

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type PGVector struct {
	Conn *pgxpool.Pool
}

func (pg *PGVector) Close() {
	if pg.Conn != nil {
		pg.Conn.Close()
	}
}

func NewPGVector(connString string) (*PGVector, error) {
	pool, err := pgxpool.Connect(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return &PGVector{Conn: pool}, nil
}

func (pg *PGVector) SaveEmbeddings(ctx context.Context, docID string, embedding []float32, metadata map[string]interface{}) error {
	vector := pgvector.NewVector(embedding)

	query := `INSERT INTO ollama_embeddings (doc_id, embedding, metadata) VALUES ($1, $2, $3)`

	_, err := pg.Conn.Exec(ctx, query, docID, vector, metadata)
	if err != nil {
		return fmt.Errorf("failed to insert document: %w", err)
	}
	return nil
}

func (pg *PGVector) CreateTable(ctx context.Context) error {
	query := `
        CREATE EXTENSION IF NOT EXISTS vector;
        
        CREATE TABLE IF NOT EXISTS ollama_embeddings (
            id SERIAL PRIMARY KEY,
            doc_id TEXT NOT NULL,
            embedding vector(768),
            metadata JSONB,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );

        CREATE INDEX IF NOT EXISTS ollama_embeddings_idx
            ON ollama_embeddings USING ivfflat (embedding vector_cosine_ops)
            WITH (lists = 100);
    `
	_, err := pg.Conn.Exec(ctx, query)
	return err
}
