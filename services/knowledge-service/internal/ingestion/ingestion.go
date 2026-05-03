package ingestion

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/chunking"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/embedding"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/repository"
)

type Service struct {
	repo      repository.KnowledgeRepository
	chunker   chunking.Chunker
	embedder  embedding.Client
	idFactory func(prefix string) string
	now       func() time.Time
}

func NewService(repo repository.KnowledgeRepository, chunker chunking.Chunker, embedder embedding.Client) *Service {
	return &Service{
		repo:     repo,
		chunker:  chunker,
		embedder: embedder,
		idFactory: func(prefix string) string {
			return fmt.Sprintf("%s-%d", prefix, time.Now().UTC().UnixNano())
		},
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

func (s *Service) ImportDocument(ctx context.Context, input model.ImportDocumentInput) (model.Document, error) {
	document := model.Document{
		DocumentID: s.idFactory("doc"),
		Title:      strings.TrimSpace(input.Title),
		SourceType: normalizeSourceType(input.SourceType),
		Tags:       sanitizeStrings(input.Tags),
		OriginPath: strings.TrimSpace(input.OriginPath),
		Content:    normalizeContent(input.Content),
		CreatedAt:  s.now(),
	}

	if document.Title == "" {
		document.Title = fallbackTitle(document.OriginPath, document.SourceType)
	}

	splitChunks := s.chunker.Split(document.SourceType, document.Content)
	texts := make([]string, 0, len(splitChunks))
	for _, chunk := range splitChunks {
		texts = append(texts, chunk.Content)
	}
	vectors, err := s.embedder.Embed(ctx, texts)
	if err != nil {
		return model.Document{}, err
	}

	document.Chunks = make([]model.Chunk, 0, len(splitChunks))
	for i, piece := range splitChunks {
		vector := embedding.Vector{}
		if i < len(vectors) {
			vector = vectors[i]
		}
		document.Chunks = append(document.Chunks, model.Chunk{
			ChunkID:       s.idFactory("chunk"),
			DocumentID:    document.DocumentID,
			DocumentTitle: document.Title,
			Content:       piece.Content,
			Heading:       piece.Heading,
			Index:         piece.Index,
			OriginPath:    document.OriginPath,
			Tags:          append([]string(nil), document.Tags...),
			Vector:        vector,
		})
	}

	if err := s.repo.SaveDocument(ctx, document); err != nil {
		return model.Document{}, err
	}
	return document, nil
}

func normalizeSourceType(sourceType string) string {
	switch strings.ToLower(strings.TrimSpace(sourceType)) {
	case "md", "markdown":
		return "markdown"
	case "txt", "text", "":
		return "txt"
	default:
		return strings.ToLower(strings.TrimSpace(sourceType))
	}
}

func fallbackTitle(originPath, sourceType string) string {
	if originPath != "" {
		parts := strings.FieldsFunc(originPath, func(r rune) bool {
			return r == '/' || r == '\\'
		})
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
	}
	return "untitled-" + sourceType
}

func normalizeContent(content string) string {
	return strings.TrimSpace(strings.ReplaceAll(content, "\r\n", "\n"))
}

func sanitizeStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}
