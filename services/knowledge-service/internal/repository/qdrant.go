package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/model"
)

type QdrantRepository struct {
	base       KnowledgeRepository
	baseURL    string
	collection string
	httpClient *http.Client
}

func NewQdrantRepository(base KnowledgeRepository, baseURL string, collection string) *QdrantRepository {
	return &QdrantRepository{
		base:       base,
		baseURL:    strings.TrimRight(baseURL, "/"),
		collection: strings.TrimSpace(collection),
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (r *QdrantRepository) SaveDocument(ctx context.Context, document model.Document) error {
	if err := r.base.SaveDocument(ctx, document); err != nil {
		return err
	}

	if err := r.ensureCollection(ctx, detectVectorSize(document)); err != nil {
		return err
	}

	points := make([]qdrantPoint, 0, len(document.Chunks))
	for _, chunk := range document.Chunks {
		if len(chunk.Vector.Values) == 0 {
			continue
		}
		points = append(points, qdrantPoint{
			ID:     chunk.ChunkID,
			Vector: float32SliceToFloat64(chunk.Vector.Values),
			Payload: qdrantPayload{
				DocumentID:    chunk.DocumentID,
				DocumentTitle: chunk.DocumentTitle,
				Content:       chunk.Content,
				Heading:       chunk.Heading,
				OriginPath:    chunk.OriginPath,
				Tags:          append([]string(nil), chunk.Tags...),
				ChunkIndex:    chunk.Index,
			},
		})
	}

	if len(points) == 0 {
		return nil
	}
	return r.upsertPoints(ctx, points)
}

func (r *QdrantRepository) ListDocuments(ctx context.Context) ([]model.Document, error) {
	return r.base.ListDocuments(ctx)
}

func (r *QdrantRepository) GetDocumentChunks(ctx context.Context, documentID string) ([]model.Chunk, error) {
	return r.base.GetDocumentChunks(ctx, documentID)
}

func (r *QdrantRepository) ListChunks(ctx context.Context) ([]model.Chunk, error) {
	return r.base.ListChunks(ctx)
}

func (r *QdrantRepository) SearchChunks(ctx context.Context, vector []float32, topK int, tags []string) ([]model.SearchResult, error) {
	if len(vector) == 0 {
		return []model.SearchResult{}, nil
	}

	if err := r.ensureCollection(ctx, len(vector)); err != nil {
		return nil, err
	}

	results, err := r.queryPoints(ctx, vector, topK, tags)
	if err != nil {
		return nil, err
	}
	if len(results) > 0 {
		return results, nil
	}

	return r.base.SearchChunks(ctx, vector, topK, tags)
}

func (r *QdrantRepository) ensureCollection(ctx context.Context, vectorSize int) error {
	if vectorSize <= 0 {
		vectorSize = 64
	}

	body, err := json.Marshal(qdrantCreateCollectionRequest{
		Vectors: qdrantVectorConfig{
			Size:     vectorSize,
			Distance: "Cosine",
		},
	})
	if err != nil {
		return fmt.Errorf("marshal qdrant collection request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, fmt.Sprintf("%s/collections/%s", r.baseURL, r.collection), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build qdrant collection request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ensure qdrant collection: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest && resp.StatusCode != http.StatusConflict {
		return fmt.Errorf("ensure qdrant collection returned status %d", resp.StatusCode)
	}
	return nil
}

func (r *QdrantRepository) upsertPoints(ctx context.Context, points []qdrantPoint) error {
	body, err := json.Marshal(map[string]any{
		"points": points,
	})
	if err != nil {
		return fmt.Errorf("marshal qdrant upsert request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, fmt.Sprintf("%s/collections/%s/points", r.baseURL, r.collection), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build qdrant upsert request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("upsert qdrant points: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("upsert qdrant points returned status %d", resp.StatusCode)
	}
	return nil
}

func (r *QdrantRepository) queryPoints(ctx context.Context, vector []float32, topK int, tags []string) ([]model.SearchResult, error) {
	if topK <= 0 {
		topK = 5
	}

	payload := map[string]any{
		"vector":       float32SliceToFloat64(vector),
		"limit":        topK,
		"with_payload": true,
	}
	if filter := buildTagFilter(tags); filter != nil {
		payload["filter"] = filter
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal qdrant query request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/collections/%s/points/search", r.baseURL, r.collection), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build qdrant query request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query qdrant points: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("query qdrant points returned status %d", resp.StatusCode)
	}

	var result qdrantSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode qdrant query response: %w", err)
	}

	items := make([]model.SearchResult, 0, len(result.Result))
	for _, item := range result.Result {
		items = append(items, model.SearchResult{
			Chunk: model.Chunk{
				ChunkID:       item.ID,
				DocumentID:    item.Payload.DocumentID,
				DocumentTitle: item.Payload.DocumentTitle,
				Content:       item.Payload.Content,
				Heading:       item.Payload.Heading,
				Index:         item.Payload.ChunkIndex,
				OriginPath:    item.Payload.OriginPath,
				Tags:          append([]string(nil), item.Payload.Tags...),
			},
			Score: item.Score,
		})
	}

	return items, nil
}

func detectVectorSize(document model.Document) int {
	for _, chunk := range document.Chunks {
		if len(chunk.Vector.Values) > 0 {
			return len(chunk.Vector.Values)
		}
	}
	return 64
}

func float32SliceToFloat64(values []float32) []float64 {
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = float64(value)
	}
	return out
}

func buildTagFilter(tags []string) map[string]any {
	conditions := make([]map[string]any, 0, len(tags))
	for _, tag := range tags {
		trimmed := strings.TrimSpace(tag)
		if trimmed == "" {
			continue
		}
		conditions = append(conditions, map[string]any{
			"key": "tags",
			"match": map[string]any{
				"any": []string{trimmed},
			},
		})
	}
	if len(conditions) == 0 {
		return nil
	}
	return map[string]any{
		"must": conditions,
	}
}

type qdrantCreateCollectionRequest struct {
	Vectors qdrantVectorConfig `json:"vectors"`
}

type qdrantVectorConfig struct {
	Size     int    `json:"size"`
	Distance string `json:"distance"`
}

type qdrantPoint struct {
	ID      string        `json:"id"`
	Vector  []float64     `json:"vector"`
	Payload qdrantPayload `json:"payload"`
}

type qdrantPayload struct {
	DocumentID    string   `json:"document_id"`
	DocumentTitle string   `json:"document_title"`
	Content       string   `json:"content"`
	Heading       string   `json:"heading"`
	OriginPath    string   `json:"origin_path"`
	Tags          []string `json:"tags"`
	ChunkIndex    int      `json:"chunk_index"`
}

type qdrantSearchResponse struct {
	Result []struct {
		ID      string        `json:"id"`
		Score   float64       `json:"score"`
		Payload qdrantPayload `json:"payload"`
	} `json:"result"`
}
