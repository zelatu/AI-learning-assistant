package handler

import (
	"context"
	"strings"

	agentv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/agent/v1"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/workflow/router"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatRuntime interface {
	Chat(context.Context, *agentv1.ChatRequest) (*agentv1.ChatResponse, error)
}

type AgentServiceHandler struct {
	agentv1.UnimplementedAgentServiceServer
	app ChatRuntime
}

func New(app ChatRuntime) *AgentServiceHandler {
	return &AgentServiceHandler{app: app}
}

func (h *AgentServiceHandler) Chat(ctx context.Context, req *agentv1.ChatRequest) (*agentv1.ChatResponse, error) {
	if strings.TrimSpace(req.GetMessage()) == "" {
		return nil, status.Error(codes.InvalidArgument, "message is required")
	}

	return h.app.Chat(ctx, req)
}

func (h *AgentServiceHandler) GeneratePlan(context.Context, *agentv1.GeneratePlanRequest) (*agentv1.GeneratePlanResponse, error) {
	return nil, router.UnsupportedRPC("GeneratePlan")
}

func (h *AgentServiceHandler) AnalyzeLearning(context.Context, *agentv1.AnalyzeLearningRequest) (*agentv1.AnalyzeLearningResponse, error) {
	return nil, router.UnsupportedRPC("AnalyzeLearning")
}
