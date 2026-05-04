package qa

import (
	"context"
	"fmt"
	"strings"
	"time"

	knowledgev1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/knowledge/v1"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/prompts"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const ChainName = "qa"

type Workflow struct {
	knowledgeClient knowledgev1.KnowledgeServiceClient
	topK            int32
}

func NewWorkflow(knowledgeClient knowledgev1.KnowledgeServiceClient, topK int32) *Workflow {
	return &Workflow{
		knowledgeClient: knowledgeClient,
		topK:            topK,
	}
}

func (w *Workflow) Run(ctx context.Context, req model.ChatRequest) (model.ChatResult, error) {
	if strings.TrimSpace(req.Message) == "" {
		return model.ChatResult{}, status.Error(codes.InvalidArgument, "message is required")
	}

	if w.knowledgeClient == nil {
		return model.ChatResult{}, status.Error(codes.FailedPrecondition, "knowledge service client is not configured")
	}

	searchResp, err := w.knowledgeClient.SearchKnowledge(ctx, &knowledgev1.SearchKnowledgeRequest{
		Query: req.Message,
		TopK:  normalizeTopK(w.topK),
	})
	if err != nil {
		return model.ChatResult{}, err
	}

	chunks := make([]model.KnowledgeChunk, 0, len(searchResp.GetChunks()))
	for _, chunk := range searchResp.GetChunks() {
		chunks = append(chunks, model.KnowledgeChunk{
			DocumentID:    chunk.GetDocumentId(),
			DocumentTitle: chunk.GetDocumentTitle(),
			Content:       chunk.GetContent(),
			Score:         chunk.GetScore(),
			OriginPath:    chunk.GetOriginPath(),
		})
	}

	return model.ChatResult{
		ConversationID: ensureConversationID(req.ConversationID),
		Mode:           ChainName,
		Answer:         buildAnswer(req.Message, chunks),
		Citations:      buildCitations(chunks),
	}, nil
}

func buildAnswer(question string, chunks []model.KnowledgeChunk) string {
	if len(chunks) == 0 {
		return fmt.Sprintf("I could not find supporting knowledge for %q in the current knowledge base.", question)
	}

	var builder strings.Builder
	builder.WriteString("Based on the retrieved knowledge base context, ")
	builder.WriteString(summarizeChunk(chunks[0].Content))

	if len(chunks) > 1 {
		builder.WriteString(" Also, ")
		builder.WriteString(summarizeChunk(chunks[1].Content))
	}

	builder.WriteString(" Sources are attached as citations.")
	_ = prompts.QASystemPrompt
	return builder.String()
}

func buildCitations(chunks []model.KnowledgeChunk) []model.Citation {
	citations := make([]model.Citation, 0, len(chunks))
	for _, chunk := range chunks {
		citations = append(citations, model.Citation{
			DocumentTitle: defaultString(chunk.DocumentTitle, "Untitled document"),
			Snippet:       snippet(chunk.Content),
			OriginPath:    chunk.OriginPath,
		})
	}
	return citations
}

func summarizeChunk(content string) string {
	text := strings.TrimSpace(content)
	if text == "" {
		return "the retrieved context does not contain usable text."
	}
	text = strings.ReplaceAll(text, "\n", " ")
	if len(text) <= 180 {
		return text
	}
	return strings.TrimSpace(text[:180]) + "..."
}

func snippet(content string) string {
	text := strings.TrimSpace(strings.ReplaceAll(content, "\n", " "))
	if len(text) <= 220 {
		return text
	}
	return strings.TrimSpace(text[:220]) + "..."
}

func normalizeTopK(topK int32) int32 {
	if topK <= 0 {
		return 3
	}
	return topK
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func ensureConversationID(conversationID string) string {
	if strings.TrimSpace(conversationID) != "" {
		return strings.TrimSpace(conversationID)
	}
	return fmt.Sprintf("conv-%d", time.Now().UTC().UnixNano())
}
