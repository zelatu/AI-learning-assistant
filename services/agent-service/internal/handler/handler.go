package handler

import (
	"context"
	"strings"

	agentv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/agent/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ChatRuntime interface {
	Chat(context.Context, *agentv1.ChatRequest) (*agentv1.ChatResponse, error)
	GeneratePlan(context.Context, *agentv1.GeneratePlanRequest) (*agentv1.GeneratePlanResponse, error)
	AnalyzeLearning(context.Context, *agentv1.AnalyzeLearningRequest) (*agentv1.AnalyzeLearningResponse, error)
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

func (h *AgentServiceHandler) GeneratePlan(ctx context.Context, req *agentv1.GeneratePlanRequest) (*agentv1.GeneratePlanResponse, error) {
	if strings.TrimSpace(req.GetGoal()) == "" {
		return nil, status.Error(codes.InvalidArgument, "goal is required")
	}

	return h.app.GeneratePlan(ctx, req)
}

func (h *AgentServiceHandler) AnalyzeLearning(ctx context.Context, req *agentv1.AnalyzeLearningRequest) (*agentv1.AnalyzeLearningResponse, error) {
	if strings.TrimSpace(req.GetQuestion()) == "" {
		return nil, status.Error(codes.InvalidArgument, "question is required")
	}

	return h.app.AnalyzeLearning(ctx, req)
}
