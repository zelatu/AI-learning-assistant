package service

import (
	"context"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/client"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/model"
)

type KnowledgeService struct {
	client client.KnowledgeClient
}

func NewKnowledge(client client.KnowledgeClient) *KnowledgeService {
	return &KnowledgeService{client: client}
}

func (s *KnowledgeService) ImportDocument(ctx context.Context, req model.ImportKnowledgeRequest) (string, error) {
	return s.client.ImportDocument(ctx, req)
}

func (s *KnowledgeService) ListDocuments(ctx context.Context, req model.ListKnowledgeDocumentsRequest) (model.ListKnowledgeDocumentsResponse, error) {
	return s.client.ListDocuments(ctx, req)
}

func (s *KnowledgeService) SearchKnowledge(ctx context.Context, req model.SearchKnowledgeRequest) (model.SearchKnowledgeResponse, error) {
	return s.client.SearchKnowledge(ctx, req)
}

func (s *KnowledgeService) GetDocumentChunks(ctx context.Context, documentID string) (model.GetDocumentChunksResponse, error) {
	return s.client.GetDocumentChunks(ctx, documentID)
}
