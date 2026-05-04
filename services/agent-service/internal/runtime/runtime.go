package runtime

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/client"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/config"
	agentv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/agent/v1"
	commonv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/common/v1"
	userv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/user/v1"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/workflow/router"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type QAWorkflow interface {
	Run(context.Context, model.ChatRequest) (model.ChatResult, error)
}

type ReActWorkflow interface {
	Run(context.Context, model.AnalyzeRequest) (model.AnalyzeResult, error)
}

type PlanWorkflow interface {
	Run(context.Context, model.PlanRequest) (model.PlanResult, error)
}

type App struct {
	cfg           config.Config
	router        *router.Router
	deps          *client.Dependencies
	qaWorkflow    QAWorkflow
	reactWorkflow ReActWorkflow
	planWorkflow  PlanWorkflow
}

func New(cfg config.Config, deps *client.Dependencies, qaWorkflow QAWorkflow, reactWorkflow ReActWorkflow, planWorkflow PlanWorkflow) *App {
	return &App{
		cfg:           cfg,
		router:        router.New(),
		deps:          deps,
		qaWorkflow:    qaWorkflow,
		reactWorkflow: reactWorkflow,
		planWorkflow:  planWorkflow,
	}
}

func (a *App) Chat(ctx context.Context, req *agentv1.ChatRequest) (*agentv1.ChatResponse, error) {
	input := model.ChatRequest{
		UserID:         strings.TrimSpace(req.GetUserId()),
		ConversationID: strings.TrimSpace(req.GetConversationId()),
		Mode:           strings.TrimSpace(req.GetMode()),
		Message:        strings.TrimSpace(req.GetMessage()),
	}

	mode, err := a.router.Resolve(input.Mode)
	if err != nil {
		return nil, err
	}

	input.Mode = mode
	result, err := a.qaWorkflow.Run(ctx, input)
	if err != nil {
		return nil, err
	}

	a.persistHistory(ctx, input, result)

	return &agentv1.ChatResponse{
		ConversationId: result.ConversationID,
		Mode:           result.Mode,
		Answer:         result.Answer,
		Citations:      citationsToProto(result.Citations),
	}, nil
}

func (a *App) PersistHistoryEnabled() bool {
	return a.cfg.PersistChatHistory && a.deps != nil && a.deps.UserClient != nil
}

func (a *App) AnalyzeLearning(ctx context.Context, req *agentv1.AnalyzeLearningRequest) (*agentv1.AnalyzeLearningResponse, error) {
	if a.reactWorkflow == nil {
		return nil, router.UnsupportedRPC("AnalyzeLearning")
	}

	result, err := a.reactWorkflow.Run(ctx, model.AnalyzeRequest{
		UserID:   strings.TrimSpace(req.GetUserId()),
		Question: strings.TrimSpace(req.GetQuestion()),
	})
	if err != nil {
		return nil, err
	}

	return &agentv1.AnalyzeLearningResponse{
		Mode:   result.Mode,
		Answer: result.Answer,
		Steps:  stepsToProto(result.Steps),
	}, nil
}

func (a *App) GeneratePlan(ctx context.Context, req *agentv1.GeneratePlanRequest) (*agentv1.GeneratePlanResponse, error) {
	if a.planWorkflow == nil {
		return nil, router.UnsupportedRPC("GeneratePlan")
	}

	result, err := a.planWorkflow.Run(ctx, model.PlanRequest{
		UserID:       strings.TrimSpace(req.GetUserId()),
		Goal:         strings.TrimSpace(req.GetGoal()),
		DurationDays: req.GetDurationDays(),
	})
	if err != nil {
		return nil, err
	}

	return &agentv1.GeneratePlanResponse{
		Summary: result.Summary,
		Items:   planItemsToProto(result.Items),
	}, nil
}

func (a *App) persistHistory(ctx context.Context, input model.ChatRequest, result model.ChatResult) {
	if !a.PersistHistoryEnabled() || input.UserID == "" {
		return
	}

	_, _ = a.deps.UserClient.SaveChatHistory(ctx, &userv1.SaveChatHistoryRequest{
		UserId:         input.UserID,
		ConversationId: result.ConversationID,
		Mode:           result.Mode,
		Question:       input.Message,
		Answer:         result.Answer,
		CreatedAt:      timestamppb.New(time.Now().UTC()),
	})
}

func EnsureConversationID(conversationID string) string {
	if strings.TrimSpace(conversationID) != "" {
		return strings.TrimSpace(conversationID)
	}
	return fmt.Sprintf("conv-%d", time.Now().UTC().UnixNano())
}

func citationsToProto(items []model.Citation) []*commonv1.Citation {
	out := make([]*commonv1.Citation, 0, len(items))
	for _, item := range items {
		out = append(out, &commonv1.Citation{
			DocumentTitle: item.DocumentTitle,
			Snippet:       item.Snippet,
			OriginPath:    item.OriginPath,
		})
	}
	return out
}

func stepsToProto(items []model.ToolStep) []*commonv1.ToolStep {
	out := make([]*commonv1.ToolStep, 0, len(items))
	for _, item := range items {
		out = append(out, &commonv1.ToolStep{
			Tool:        item.Tool,
			Observation: item.Observation,
		})
	}
	return out
}

func planItemsToProto(items []model.PlanItem) []*commonv1.PlanItem {
	out := make([]*commonv1.PlanItem, 0, len(items))
	for _, item := range items {
		out = append(out, &commonv1.PlanItem{
			Day:   item.Day,
			Title: item.Title,
			Tasks: append([]string(nil), item.Tasks...),
		})
	}
	return out
}
