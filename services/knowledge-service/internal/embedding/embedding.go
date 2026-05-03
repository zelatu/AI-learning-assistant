package embedding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

type Vector struct {
	Values []float32
}

type Client interface {
	Embed(ctx context.Context, texts []string) ([]Vector, error)
	ProviderName() string
}

type Config struct {
	Provider string
	APIKey   string
	Endpoint string
	Model    string
}

func NewClient(cfg Config) Client {
	if strings.EqualFold(cfg.Provider, "dashscope") && strings.TrimSpace(cfg.APIKey) != "" {
		return &DashScopeClient{
			apiKey:     cfg.APIKey,
			endpoint:   cfg.Endpoint,
			model:      cfg.Model,
			httpClient: &http.Client{Timeout: 20 * time.Second},
		}
	}
	return StubClient{dimension: 64}
}

type StubClient struct {
	dimension int
}

func (c StubClient) ProviderName() string {
	return "stub"
}

func (c StubClient) Embed(_ context.Context, texts []string) ([]Vector, error) {
	vectors := make([]Vector, 0, len(texts))
	for _, text := range texts {
		vectors = append(vectors, hashVector(strings.TrimSpace(text), c.dimension))
	}
	return vectors, nil
}

type DashScopeClient struct {
	apiKey     string
	endpoint   string
	model      string
	httpClient *http.Client
}

func (c *DashScopeClient) ProviderName() string {
	return "dashscope"
}

func (c *DashScopeClient) Embed(ctx context.Context, texts []string) ([]Vector, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	payload := dashScopeEmbeddingRequest{
		Model: c.model,
		Input: dashScopeEmbeddingInput{Texts: texts},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal embedding request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create embedding request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call dashscope embeddings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("dashscope embeddings returned status %d", resp.StatusCode)
	}

	var result dashScopeEmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode dashscope embeddings: %w", err)
	}

	vectors := make([]Vector, 0, len(result.Output.Embeddings))
	for _, item := range result.Output.Embeddings {
		values := make([]float32, len(item.Embedding))
		for i, value := range item.Embedding {
			values[i] = float32(value)
		}
		vectors = append(vectors, normalize(Vector{Values: values}))
	}
	return vectors, nil
}

func hashVector(text string, dimension int) Vector {
	if dimension <= 0 {
		dimension = 64
	}
	values := make([]float32, dimension)
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return Vector{Values: values}
	}
	for _, word := range words {
		sum := sha256.Sum256([]byte(word))
		index := int(binary.LittleEndian.Uint32(sum[:4]) % uint32(dimension))
		weight := float32(binary.LittleEndian.Uint16(sum[4:6])%1000)/1000 + 0.1
		values[index] += weight
	}
	return normalize(Vector{Values: values})
}

func CosineSimilarity(a, b Vector) float64 {
	if len(a.Values) == 0 || len(a.Values) != len(b.Values) {
		return 0
	}
	var dot float64
	var normA float64
	var normB float64
	for i := range a.Values {
		av := float64(a.Values[i])
		bv := float64(b.Values[i])
		dot += av * bv
		normA += av * av
		normB += bv * bv
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func normalize(vector Vector) Vector {
	var norm float64
	for _, value := range vector.Values {
		norm += float64(value * value)
	}
	if norm == 0 {
		return vector
	}
	scale := float32(1 / math.Sqrt(norm))
	for i := range vector.Values {
		vector.Values[i] *= scale
	}
	return vector
}

type dashScopeEmbeddingRequest struct {
	Model string                  `json:"model"`
	Input dashScopeEmbeddingInput `json:"input"`
}

type dashScopeEmbeddingInput struct {
	Texts []string `json:"texts"`
}

type dashScopeEmbeddingResponse struct {
	Output struct {
		Embeddings []struct {
			TextIndex int       `json:"text_index"`
			Embedding []float64 `json:"embedding"`
		} `json:"embeddings"`
	} `json:"output"`
}
