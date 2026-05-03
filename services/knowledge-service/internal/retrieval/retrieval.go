package retrieval

import (
	"context"
	"sort"
	"strings"

	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/embedding"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/repository"
)

type Service struct {
	repo     repository.KnowledgeRepository
	embedder embedding.Client
}

func NewService(repo repository.KnowledgeRepository, embedder embedding.Client) *Service {
	return &Service{repo: repo, embedder: embedder}
}

func (s *Service) Search(ctx context.Context, request model.SearchRequest) ([]model.SearchResult, error) {
	query := strings.TrimSpace(request.Query)
	if query == "" {
		return []model.SearchResult{}, nil
	}

	queryVectors, err := s.embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}

	vectorValues := queryVectors[0].Values
	topK := normalizeTopK(request.TopK, 1000)
	repoResults, err := s.repo.SearchChunks(ctx, vectorValues, topK, request.Tags)
	if err != nil {
		return nil, err
	}

	results := make([]model.SearchResult, 0, len(repoResults))
	for _, result := range repoResults {
		result.Score += lexicalBonus(query, result.Chunk.Content, result.Chunk.Heading)
		if result.Score > 0 {
			results = append(results, result)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Chunk.Index < results[j].Chunk.Index
		}
		return results[i].Score > results[j].Score
	})

	limit := normalizeTopK(request.TopK, len(results))
	return results[:limit], nil
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, tag := range tags {
		trimmed := strings.ToLower(strings.TrimSpace(tag))
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func matchesAll(required, available []string) bool {
	index := make(map[string]struct{}, len(available))
	for _, item := range available {
		index[item] = struct{}{}
	}
	for _, item := range required {
		if _, ok := index[item]; !ok {
			return false
		}
	}
	return true
}

func lexicalBonus(query, content, heading string) float64 {
	queryTerms := strings.Fields(strings.ToLower(query))
	if len(queryTerms) == 0 {
		return 0
	}
	text := strings.ToLower(content + " " + heading)
	score := 0.0
	for _, term := range queryTerms {
		if strings.Contains(text, term) {
			score += 0.08
		}
	}
	return score
}

func normalizeTopK(topK int32, size int) int {
	if size == 0 {
		return 0
	}
	if topK <= 0 {
		topK = 5
	}
	if int(topK) > size {
		return size
	}
	return int(topK)
}
