package service

import (
	"context"
	"strings"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/client"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/model"
)

type AgentService struct {
	client client.AgentClient
}

func NewAgent(client client.AgentClient) *AgentService {
	return &AgentService{client: client}
}

func (s *AgentService) Chat(ctx context.Context, userID string, req model.ChatRequest) (model.ChatResponse, error) {
	mode := strings.TrimSpace(req.Mode)
	switch mode {
	case "qa", "react", "plan":
	default:
		return model.ChatResponse{}, ErrInvalidChatMode
	}

	return s.client.Chat(ctx, userID, model.ChatRequest{
		Mode:           mode,
		Message:        strings.TrimSpace(req.Message),
		ConversationID: strings.TrimSpace(req.ConversationID),
		Stream:         req.Stream,
	})
}

func (s *AgentService) AnalyzeLearning(ctx context.Context, userID string, req model.AnalyzeRequest) (model.AnalyzeResponse, error) {
	if strings.TrimSpace(req.Question) == "" {
		return model.AnalyzeResponse{}, ErrInvalidAnalyze
	}

	return s.client.AnalyzeLearning(ctx, userID, model.AnalyzeRequest{
		Question: strings.TrimSpace(req.Question),
	})
}

func (s *AgentService) GeneratePlan(ctx context.Context, userID string, req model.PlanRequest) (model.PlanResponse, error) {
	if strings.TrimSpace(req.Goal) == "" {
		return model.PlanResponse{}, ErrInvalidPlan
	}

	return s.client.GeneratePlan(ctx, userID, model.PlanRequest{
		Goal:         strings.TrimSpace(req.Goal),
		DurationDays: req.DurationDays,
	})
}
