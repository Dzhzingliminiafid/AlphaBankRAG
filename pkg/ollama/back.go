package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Embedder struct {
	model  string
	client *http.Client
	url    string
}

type embedResponse struct {
	Embedding []float32 `json:"embedding"`
}

func NewEmbedder(url, model string, timeout time.Duration) *Embedder {
	return &Embedder{
		url:    url,
		model:  model,
		client: &http.Client{Timeout: timeout},
	}
}

func (e *Embedder) Embed(ctx context.Context, text string) ([]float32, error) {
	body := map[string]string{
		"model":  e.model,
		"prompt": text,
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.url+"/api/embeddings", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama: %d %s", resp.StatusCode, string(respBody))
	}

	var result embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	return result.Embedding, nil
}
