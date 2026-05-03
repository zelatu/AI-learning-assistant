package repository

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"

	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/model"
)

var ErrDocumentNotFound = errors.New("document not found")

type KnowledgeRepository interface {
	SaveDocument(ctx context.Context, document model.Document) error
	ListDocuments(ctx context.Context) ([]model.Document, error)
	GetDocumentChunks(ctx context.Context, documentID string) ([]model.Chunk, error)
	ListChunks(ctx context.Context) ([]model.Chunk, error)
	SearchChunks(ctx context.Context, vector []float32, topK int, tags []string) ([]model.SearchResult, error)
}

type InMemoryKnowledgeRepository struct {
	mu            sync.RWMutex
	documents     map[string]model.Document
	documentOrder []string
}

func NewInMemoryKnowledgeRepository() *InMemoryKnowledgeRepository {
	return &InMemoryKnowledgeRepository{
		documents:     make(map[string]model.Document),
		documentOrder: make([]string, 0),
	}
}

func (r *InMemoryKnowledgeRepository) SaveDocument(_ context.Context, document model.Document) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.documents[document.DocumentID]; !ok {
		r.documentOrder = append(r.documentOrder, document.DocumentID)
	}
	r.documents[document.DocumentID] = cloneDocument(document)
	return nil
}

func (r *InMemoryKnowledgeRepository) ListDocuments(_ context.Context) ([]model.Document, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]model.Document, 0, len(r.documentOrder))
	for i := len(r.documentOrder) - 1; i >= 0; i-- {
		id := r.documentOrder[i]
		items = append(items, cloneDocument(r.documents[id]))
	}
	return items, nil
}

func (r *InMemoryKnowledgeRepository) GetDocumentChunks(_ context.Context, documentID string) ([]model.Chunk, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	document, ok := r.documents[strings.TrimSpace(documentID)]
	if !ok {
		return nil, ErrDocumentNotFound
	}
	chunks := cloneChunks(document.Chunks)
	sort.Slice(chunks, func(i, j int) bool {
		return chunks[i].Index < chunks[j].Index
	})
	return chunks, nil
}

func (r *InMemoryKnowledgeRepository) ListChunks(_ context.Context) ([]model.Chunk, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	chunks := make([]model.Chunk, 0)
	for _, id := range r.documentOrder {
		chunks = append(chunks, cloneChunks(r.documents[id].Chunks)...)
	}
	return chunks, nil
}

func (r *InMemoryKnowledgeRepository) SearchChunks(_ context.Context, vector []float32, topK int, tags []string) ([]model.SearchResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	chunks := make([]model.Chunk, 0)
	for _, id := range r.documentOrder {
		chunks = append(chunks, cloneChunks(r.documents[id].Chunks)...)
	}

	filtered := filterChunksByTags(chunks, tags)
	results := make([]model.SearchResult, 0, len(filtered))
	for _, chunk := range filtered {
		score := cosineSimilarity(vector, chunk.Vector.Values)
		if score <= 0 {
			continue
		}
		results = append(results, model.SearchResult{
			Chunk: chunk,
			Score: score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Chunk.Index < results[j].Chunk.Index
		}
		return results[i].Score > results[j].Score
	})

	if topK <= 0 || topK > len(results) {
		topK = len(results)
	}
	return results[:topK], nil
}

func filterChunksByTags(chunks []model.Chunk, tags []string) []model.Chunk {
	required := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		normalized := strings.ToLower(strings.TrimSpace(tag))
		if normalized != "" {
			required[normalized] = struct{}{}
		}
	}
	if len(required) == 0 {
		return chunks
	}

	filtered := make([]model.Chunk, 0, len(chunks))
	for _, chunk := range chunks {
		chunkTags := make(map[string]struct{}, len(chunk.Tags))
		for _, tag := range chunk.Tags {
			chunkTags[strings.ToLower(strings.TrimSpace(tag))] = struct{}{}
		}
		matched := true
		for tag := range required {
			if _, ok := chunkTags[tag]; !ok {
				matched = false
				break
			}
		}
		if matched {
			filtered = append(filtered, chunk)
		}
	}
	return filtered
}

func cosineSimilarity(a []float32, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot float64
	var normA float64
	var normB float64
	for i := range a {
		av := float64(a[i])
		bv := float64(b[i])
		dot += av * bv
		normA += av * av
		normB += bv * bv
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (sqrt(normA) * sqrt(normB))
}

func sqrt(value float64) float64 {
	guess := value
	if guess == 0 {
		return 0
	}
	for i := 0; i < 10; i++ {
		guess = 0.5 * (guess + value/guess)
	}
	return guess
}

func cloneDocument(document model.Document) model.Document {
	document.Tags = append([]string(nil), document.Tags...)
	document.Chunks = cloneChunks(document.Chunks)
	return document
}

func cloneChunks(chunks []model.Chunk) []model.Chunk {
	out := make([]model.Chunk, 0, len(chunks))
	for _, chunk := range chunks {
		chunk.Tags = append([]string(nil), chunk.Tags...)
		chunk.Vector.Values = append([]float32(nil), chunk.Vector.Values...)
		out = append(out, chunk)
	}
	return out
}
