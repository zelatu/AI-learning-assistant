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
