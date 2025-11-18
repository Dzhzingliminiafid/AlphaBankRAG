CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS ollama_embeddings (
    id SERIAL PRIMARY KEY,
    doc_id TEXT NOT NULL,
    embedding VECTOR(768),    -- для nomic-embed-text
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    )

CREATE INDEX IF NOT EXISTS ollama_embeddings_idx
    ON ollama_embeddings USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);