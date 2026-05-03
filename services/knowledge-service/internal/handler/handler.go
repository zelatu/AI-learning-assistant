package handler

import (
	"context"
	"errors"
	"strings"
	"sync"

	commonv1 "github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/gen/common/v1"
	knowledgev1 "github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/gen/knowledge/v1"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/ingestion"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/repository"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/retrieval"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type KnowledgeServiceHandler struct {
	knowledgev1.UnimplementedKnowledgeServiceServer
	repo             repository.KnowledgeRepository
	ingestionService *ingestion.Service
	retrievalService *retrieval.Service
	seedDemoData     bool
	seedOnce         sync.Once
}

func NewKnowledgeServiceHandler(repo repository.KnowledgeRepository, ingestionService *ingestion.Service, retrievalService *retrieval.Service, seedDemoData bool) *KnowledgeServiceHandler {
	return &KnowledgeServiceHandler{
		repo:             repo,
		ingestionService: ingestionService,
		retrievalService: retrievalService,
		seedDemoData:     seedDemoData,
	}
}

func (h *KnowledgeServiceHandler) ImportDocument(ctx context.Context, req *knowledgev1.ImportDocumentRequest) (*knowledgev1.ImportDocumentResponse, error) {
	if strings.TrimSpace(req.GetContent()) == "" {
		return nil, status.Error(codes.InvalidArgument, "content is required")
	}

	document, err := h.ingestionService.ImportDocument(ctx, model.ImportDocumentInput{
		Title:      req.GetTitle(),
		SourceType: req.GetSourceType(),
		Content:    req.GetContent(),
		Tags:       req.GetTags(),
		OriginPath: req.GetOriginPath(),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &knowledgev1.ImportDocumentResponse{
		DocumentId: document.DocumentID,
	}, nil
}

func (h *KnowledgeServiceHandler) ListDocuments(ctx context.Context, req *knowledgev1.ListDocumentsRequest) (*knowledgev1.ListDocumentsResponse, error) {
	h.seed(ctx)

	documents, err := h.repo.ListDocuments(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	page, pageSize := normalizePage(req.GetPage())
	start := (page - 1) * pageSize
	if start > len(documents) {
		start = len(documents)
	}
	end := start + pageSize
	if end > len(documents) {
		end = len(documents)
	}

	items := make([]*knowledgev1.Document, 0, end-start)
	for _, document := range documents[start:end] {
		items = append(items, &knowledgev1.Document{
			DocumentId: document.DocumentID,
			Title:      document.Title,
			SourceType: document.SourceType,
			Tags:       append([]string(nil), document.Tags...),
		})
	}

	return &knowledgev1.ListDocumentsResponse{
		Items: items,
		Page: &commonv1.PageResponse{
			Page:     int32(page),
			PageSize: int32(pageSize),
			Total:    int64(len(documents)),
		},
	}, nil
}

func (h *KnowledgeServiceHandler) SearchKnowledge(ctx context.Context, req *knowledgev1.SearchKnowledgeRequest) (*knowledgev1.SearchKnowledgeResponse, error) {
	h.seed(ctx)

	if strings.TrimSpace(req.GetQuery()) == "" {
		return nil, status.Error(codes.InvalidArgument, "query is required")
	}

	results, err := h.retrievalService.Search(ctx, model.SearchRequest{
		Query: req.GetQuery(),
		TopK:  req.GetTopK(),
		Tags:  req.GetTags(),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	chunks := make([]*knowledgev1.KnowledgeChunk, 0, len(results))
	for _, result := range results {
		chunks = append(chunks, chunkToProto(result.Chunk, result.Score))
	}

	return &knowledgev1.SearchKnowledgeResponse{Chunks: chunks}, nil
}

func (h *KnowledgeServiceHandler) GetDocumentChunks(ctx context.Context, req *knowledgev1.GetDocumentChunksRequest) (*knowledgev1.GetDocumentChunksResponse, error) {
	h.seed(ctx)

	if strings.TrimSpace(req.GetDocumentId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "document_id is required")
	}

	chunks, err := h.repo.GetDocumentChunks(ctx, req.GetDocumentId())
	if err != nil {
		return nil, mapError(err)
	}

	items := make([]*knowledgev1.KnowledgeChunk, 0, len(chunks))
	for _, chunk := range chunks {
		items = append(items, chunkToProto(chunk, 0))
	}

	return &knowledgev1.GetDocumentChunksResponse{Chunks: items}, nil
}

func (h *KnowledgeServiceHandler) seed(ctx context.Context) {
	if !h.seedDemoData {
		return
	}
	h.seedOnce.Do(func() {
		_, _ = h.ingestionService.ImportDocument(ctx, model.ImportDocumentInput{
			Title:      "gRPC practice guide",
			SourceType: "markdown",
			OriginPath: "docs/grpc-practice-guide.md",
			Tags:       []string{"grpc", "microservice"},
			Content: `# gRPC Practice Guide

## Why gRPC fits internal services
Frontend can speak HTTP to the gateway while backend services use strongly typed gRPC contracts for lower-friction internal calls.

## Knowledge-service responsibilities
The knowledge service stores imported materials, chunks them for retrieval, generates embeddings, and returns the most relevant context snippets.

## MVP advice
Build the import, list, search, and chunk inspection path first so the rest of the system can integrate incrementally.`,
		})
		_, _ = h.ingestionService.ImportDocument(ctx, model.ImportDocumentInput{
			Title:      "RAG implementation notes",
			SourceType: "txt",
			OriginPath: "notes/rag-implementation.txt",
			Tags:       []string{"rag", "embedding"},
			Content: `A practical RAG MVP starts with reliable ingestion. Normalize plain text, split content into overlapping chunks, and persist enough metadata to trace a retrieved chunk back to its document.

Deterministic fallback embeddings are useful during local development because they keep search runnable before the real model provider is fully wired.

Search quality improves when vector similarity is combined with a small lexical bonus for direct term overlap.`,
		})
	})
}

func chunkToProto(chunk model.Chunk, score float64) *knowledgev1.KnowledgeChunk {
	return &knowledgev1.KnowledgeChunk{
		ChunkId:       chunk.ChunkID,
		DocumentId:    chunk.DocumentID,
		DocumentTitle: chunk.DocumentTitle,
		Content:       chunk.Content,
		Score:         score,
		OriginPath:    chunk.OriginPath,
	}
}

func normalizePage(page *commonv1.PageRequest) (int, int) {
	if page == nil {
		return 1, 20
	}
	current := int(page.GetPage())
	size := int(page.GetPageSize())
	if current <= 0 {
		current = 1
	}
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return current, size
}

func mapError(err error) error {
	switch {
	case errors.Is(err, repository.ErrDocumentNotFound):
		return status.Error(codes.NotFound, err.Error())
	case err == nil:
		return nil
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
