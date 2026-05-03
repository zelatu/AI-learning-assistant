package model

import (
	"time"

	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/embedding"
)

type ImportDocumentInput struct {
	Title      string
	SourceType string
	Content    string
	Tags       []string
	OriginPath string
}

type Document struct {
	DocumentID string
	Title      string
	SourceType string
	Tags       []string
	OriginPath string
	Content    string
	Chunks     []Chunk
	CreatedAt  time.Time
}

type Chunk struct {
	ChunkID       string
	DocumentID    string
	DocumentTitle string
	Content       string
	Heading       string
	Index         int
	OriginPath    string
	Tags          []string
	Vector        embedding.Vector
}

type SearchRequest struct {
	Query string
	TopK  int32
	Tags  []string
}

type SearchResult struct {
	Chunk Chunk
	Score float64
}
