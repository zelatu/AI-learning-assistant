package client

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	agentv1 "github.com/gujiahao/ai-learning-assistant/gateway/agent"
	commonv1 "github.com/gujiahao/ai-learning-assistant/gateway/common"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/model"
	knowledgev1 "github.com/gujiahao/ai-learning-assistant/gateway/knowledge"
)

type Endpoint struct {
	Service string
	Address string
}

func Stub(service string, address string) Endpoint {
	return Endpoint{Service: service, Address: address}
}

type KnowledgeClient interface {
	ImportDocument(ctx context.Context, req model.ImportKnowledgeRequest) (string, error)
	ListDocuments(ctx context.Context, req model.ListKnowledgeDocumentsRequest) (model.ListKnowledgeDocumentsResponse, error)
	SearchKnowledge(ctx context.Context, req model.SearchKnowledgeRequest) (model.SearchKnowledgeResponse, error)
	GetDocumentChunks(ctx context.Context, documentID string) (model.GetDocumentChunksResponse, error)
	Close() error
}

type AgentClient interface {
	Chat(ctx context.Context, userID string, req model.ChatRequest) (model.ChatResponse, error)
	AnalyzeLearning(ctx context.Context, userID string, req model.AnalyzeRequest) (model.AnalyzeResponse, error)
	GeneratePlan(ctx context.Context, userID string, req model.PlanRequest) (model.PlanResponse, error)
	Close() error
}

type GRPCAgentClient struct {
	conn   *grpc.ClientConn
	client agentv1.AgentServiceClient
}

func NewGRPCAgentClient(address string) (*GRPCAgentClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("dial agent-service grpc at %s: %w", address, err)
	}

	return &GRPCAgentClient{
		conn:   conn,
		client: agentv1.NewAgentServiceClient(conn),
	}, nil
}

func (c *GRPCAgentClient) Chat(ctx context.Context, userID string, req model.ChatRequest) (model.ChatResponse, error) {
	resp, err := c.client.Chat(ctx, &agentv1.ChatRequest{
		UserId:         userID,
		ConversationId: req.ConversationID,
		Mode:           req.Mode,
		Message:        req.Message,
	})
	if err != nil {
		return model.ChatResponse{}, err
	}

	citations := make([]model.Citation, 0, len(resp.GetCitations()))
	for _, citation := range resp.GetCitations() {
		citations = append(citations, model.Citation{
			DocumentTitle: citation.GetDocumentTitle(),
			Snippet:       citation.GetSnippet(),
			OriginPath:    citation.GetOriginPath(),
		})
	}

	return model.ChatResponse{
		ConversationID: resp.GetConversationId(),
		Mode:           resp.GetMode(),
		Answer:         resp.GetAnswer(),
		Citations:      citations,
	}, nil
}

func (c *GRPCAgentClient) AnalyzeLearning(ctx context.Context, userID string, req model.AnalyzeRequest) (model.AnalyzeResponse, error) {
	resp, err := c.client.AnalyzeLearning(ctx, &agentv1.AnalyzeLearningRequest{
		UserId:   userID,
		Question: req.Question,
	})
	if err != nil {
		return model.AnalyzeResponse{}, err
	}

	steps := make([]model.ToolStep, 0, len(resp.GetSteps()))
	for _, step := range resp.GetSteps() {
		steps = append(steps, model.ToolStep{
			Tool:        step.GetTool(),
			Observation: step.GetObservation(),
		})
	}

	return model.AnalyzeResponse{
		Mode:   resp.GetMode(),
		Answer: resp.GetAnswer(),
		Steps:  steps,
	}, nil
}

func (c *GRPCAgentClient) GeneratePlan(ctx context.Context, userID string, req model.PlanRequest) (model.PlanResponse, error) {
	resp, err := c.client.GeneratePlan(ctx, &agentv1.GeneratePlanRequest{
		UserId:       userID,
		Goal:         req.Goal,
		DurationDays: req.DurationDays,
	})
	if err != nil {
		return model.PlanResponse{}, err
	}

	items := make([]model.PlanItem, 0, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		items = append(items, model.PlanItem{
			Day:   item.GetDay(),
			Title: item.GetTitle(),
			Tasks: append([]string(nil), item.GetTasks()...),
		})
	}

	return model.PlanResponse{
		Summary: resp.GetSummary(),
		Items:   items,
	}, nil
}

func (c *GRPCAgentClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

type GRPCKnowledgeClient struct {
	conn   *grpc.ClientConn
	client knowledgev1.KnowledgeServiceClient
}

func NewGRPCKnowledgeClient(address string) (*GRPCKnowledgeClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("dial knowledge-service grpc at %s: %w", address, err)
	}

	return &GRPCKnowledgeClient{
		conn:   conn,
		client: knowledgev1.NewKnowledgeServiceClient(conn),
	}, nil
}

func (c *GRPCKnowledgeClient) ImportDocument(ctx context.Context, req model.ImportKnowledgeRequest) (string, error) {
	resp, err := c.client.ImportDocument(ctx, &knowledgev1.ImportDocumentRequest{
		Title:      req.Title,
		SourceType: req.SourceType,
		Content:    req.Content,
		Tags:       req.Tags,
		OriginPath: req.OriginPath,
	})
	if err != nil {
		return "", err
	}
	return resp.GetDocumentId(), nil
}

func (c *GRPCKnowledgeClient) ListDocuments(ctx context.Context, req model.ListKnowledgeDocumentsRequest) (model.ListKnowledgeDocumentsResponse, error) {
	resp, err := c.client.ListDocuments(ctx, &knowledgev1.ListDocumentsRequest{
		Page: &commonv1.PageRequest{
			Page:     int32(req.Page),
			PageSize: int32(req.PageSize),
		},
	})
	if err != nil {
		return model.ListKnowledgeDocumentsResponse{}, err
	}

	items := make([]model.KnowledgeDocument, 0, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		items = append(items, model.KnowledgeDocument{
			DocumentID: item.GetDocumentId(),
			Title:      item.GetTitle(),
			SourceType: item.GetSourceType(),
			Tags:       append([]string(nil), item.GetTags()...),
		})
	}

	return model.ListKnowledgeDocumentsResponse{
		Items: items,
		Page: model.PageResponse{
			Page:     int(resp.GetPage().GetPage()),
			PageSize: int(resp.GetPage().GetPageSize()),
			Total:    int(resp.GetPage().GetTotal()),
		},
	}, nil
}

func (c *GRPCKnowledgeClient) SearchKnowledge(ctx context.Context, req model.SearchKnowledgeRequest) (model.SearchKnowledgeResponse, error) {
	resp, err := c.client.SearchKnowledge(ctx, &knowledgev1.SearchKnowledgeRequest{
		Query: req.Query,
		TopK:  int32(req.TopK),
		Tags:  req.Tags,
	})
	if err != nil {
		return model.SearchKnowledgeResponse{}, err
	}

	chunks := make([]model.KnowledgeChunk, 0, len(resp.GetChunks()))
	for _, chunk := range resp.GetChunks() {
		chunks = append(chunks, protoChunkToModel(chunk))
	}

	return model.SearchKnowledgeResponse{Chunks: chunks}, nil
}

func (c *GRPCKnowledgeClient) GetDocumentChunks(ctx context.Context, documentID string) (model.GetDocumentChunksResponse, error) {
	resp, err := c.client.GetDocumentChunks(ctx, &knowledgev1.GetDocumentChunksRequest{
		DocumentId: documentID,
	})
	if err != nil {
		return model.GetDocumentChunksResponse{}, err
	}

	chunks := make([]model.KnowledgeChunk, 0, len(resp.GetChunks()))
	for _, chunk := range resp.GetChunks() {
		chunks = append(chunks, protoChunkToModel(chunk))
	}

	return model.GetDocumentChunksResponse{Chunks: chunks}, nil
}

func (c *GRPCKnowledgeClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func protoChunkToModel(chunk *knowledgev1.KnowledgeChunk) model.KnowledgeChunk {
	return model.KnowledgeChunk{
		ChunkID:       chunk.GetChunkId(),
		DocumentID:    chunk.GetDocumentId(),
		DocumentTitle: chunk.GetDocumentTitle(),
		Content:       chunk.GetContent(),
		Score:         chunk.GetScore(),
		OriginPath:    chunk.GetOriginPath(),
	}
}

// FallbackStubKnowledgeClient remains available for local fallback when grpc is unavailable.
type FallbackStubKnowledgeClient struct {
	endpoint  Endpoint
	mu        sync.RWMutex
	documents []knowledgeDocumentRecord
}

type knowledgeDocumentRecord struct {
	document model.KnowledgeDocument
	chunks   []model.KnowledgeChunk
}

func NewFallbackStubKnowledgeClient(endpoint Endpoint) *FallbackStubKnowledgeClient {
	seedDocumentID := "doc_demo_grpc"

	return &FallbackStubKnowledgeClient{
		endpoint: endpoint,
		documents: []knowledgeDocumentRecord{
			{
				document: model.KnowledgeDocument{
					DocumentID: seedDocumentID,
					Title:      "grpc quick notes",
					SourceType: "markdown",
					Tags:       []string{"grpc", "microservice", "training-camp"},
				},
				chunks: []model.KnowledgeChunk{
					{
						ChunkID:       "chunk_demo_grpc_1",
						DocumentID:    seedDocumentID,
						DocumentTitle: "grpc quick notes",
						Content:       "gRPC is the preferred internal RPC protocol for service-to-service communication in the MVP architecture.",
						Score:         0.92,
						OriginPath:    "docs/grpc-quick-notes.md",
					},
					{
						ChunkID:       "chunk_demo_grpc_2",
						DocumentID:    seedDocumentID,
						DocumentTitle: "grpc quick notes",
						Content:       "The gateway exposes HTTP APIs while downstream services like knowledge-service can stay behind gRPC contracts.",
						Score:         0.88,
						OriginPath:    "docs/grpc-quick-notes.md",
					},
				},
			},
		},
	}
}

func (c *FallbackStubKnowledgeClient) ImportDocument(_ context.Context, req model.ImportKnowledgeRequest) (string, error) {
	documentID := "doc_" + uuid.NewString()
	document := model.KnowledgeDocument{
		DocumentID: documentID,
		Title:      req.Title,
		SourceType: req.SourceType,
		Tags:       append([]string(nil), req.Tags...),
	}

	chunkContent := strings.TrimSpace(req.Content)
	if chunkContent == "" {
		chunkContent = fmt.Sprintf("Stub import accepted by gateway for %s; waiting for knowledge-service ingestion.", req.Title)
	}

	record := knowledgeDocumentRecord{
		document: document,
		chunks: []model.KnowledgeChunk{
			{
				ChunkID:       "chunk_" + uuid.NewString(),
				DocumentID:    documentID,
				DocumentTitle: req.Title,
				Content:       chunkContent,
				Score:         1,
				OriginPath:    req.OriginPath,
			},
		},
	}

	c.mu.Lock()
	c.documents = append([]knowledgeDocumentRecord{record}, c.documents...)
	c.mu.Unlock()

	return documentID, nil
}

func (c *FallbackStubKnowledgeClient) ListDocuments(_ context.Context, req model.ListKnowledgeDocumentsRequest) (model.ListKnowledgeDocumentsResponse, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	total := len(c.documents)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	items := make([]model.KnowledgeDocument, 0, end-start)
	for _, record := range c.documents[start:end] {
		items = append(items, record.document)
	}

	return model.ListKnowledgeDocumentsResponse{
		Items: items,
		Page: model.PageResponse{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}, nil
}

func (c *FallbackStubKnowledgeClient) SearchKnowledge(_ context.Context, req model.SearchKnowledgeRequest) (model.SearchKnowledgeResponse, error) {
	topK := req.TopK
	if topK <= 0 {
		topK = 5
	}

	queryTerms := normalizeTerms(req.Query)
	tagFilter := make(map[string]struct{}, len(req.Tags))
	for _, tag := range req.Tags {
		normalized := strings.ToLower(strings.TrimSpace(tag))
		if normalized != "" {
			tagFilter[normalized] = struct{}{}
		}
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	type scoredChunk struct {
		chunk model.KnowledgeChunk
		score float64
	}

	scored := make([]scoredChunk, 0, topK)
	for _, record := range c.documents {
		if len(tagFilter) > 0 && !documentMatchesTags(record.document, tagFilter) {
			continue
		}

		for _, chunk := range record.chunks {
			score := stubSearchScore(queryTerms, record.document.Title, chunk.Content)
			if score <= 0 {
				continue
			}
			chunk.Score = score
			scored = append(scored, scoredChunk{
				chunk: chunk,
				score: score,
			})
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].chunk.ChunkID < scored[j].chunk.ChunkID
		}
		return scored[i].score > scored[j].score
	})

	chunks := make([]model.KnowledgeChunk, 0, topK)
	for _, item := range scored {
		chunks = append(chunks, item.chunk)
		if len(chunks) >= topK {
			break
		}
	}

	return model.SearchKnowledgeResponse{Chunks: chunks}, nil
}

func (c *FallbackStubKnowledgeClient) GetDocumentChunks(_ context.Context, documentID string) (model.GetDocumentChunksResponse, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, record := range c.documents {
		if record.document.DocumentID == documentID {
			chunks := append([]model.KnowledgeChunk(nil), record.chunks...)
			return model.GetDocumentChunksResponse{Chunks: chunks}, nil
		}
	}

	return model.GetDocumentChunksResponse{}, fmt.Errorf("document %s not found in stub knowledge client", documentID)
}

func (c *FallbackStubKnowledgeClient) Close() error {
	return nil
}

func documentMatchesTags(document model.KnowledgeDocument, tagFilter map[string]struct{}) bool {
	for _, tag := range document.Tags {
		if _, ok := tagFilter[strings.ToLower(strings.TrimSpace(tag))]; ok {
			return true
		}
	}

	return false
}

func normalizeTerms(query string) []string {
	seen := make(map[string]struct{})
	terms := make([]string, 0)
	for _, term := range strings.Fields(strings.ToLower(strings.TrimSpace(query))) {
		if term == "" {
			continue
		}
		if _, ok := seen[term]; ok {
			continue
		}
		seen[term] = struct{}{}
		terms = append(terms, term)
	}
	return terms
}

func stubSearchScore(queryTerms []string, title string, content string) float64 {
	if len(queryTerms) == 0 {
		return 0
	}

	text := strings.ToLower(title + " " + content)
	score := 0.0
	for _, term := range queryTerms {
		if strings.Contains(text, term) {
			score += 0.5
		}
	}
	return score
}
