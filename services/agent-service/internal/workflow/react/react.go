package react

import (
	"context"
	"fmt"
	"strings"

	knowledgev1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/knowledge/v1"
	userv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/user/v1"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/prompts"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const ChainName = "react"

type Workflow struct {
	userClient      userv1.UserServiceClient
	knowledgeClient knowledgev1.KnowledgeServiceClient
	topK            int32
}

func NewWorkflow(userClient userv1.UserServiceClient, knowledgeClient knowledgev1.KnowledgeServiceClient, topK int32) *Workflow {
	return &Workflow{
		userClient:      userClient,
		knowledgeClient: knowledgeClient,
		topK:            topK,
	}
}

func (w *Workflow) Run(ctx context.Context, req model.AnalyzeRequest) (model.AnalyzeResult, error) {
	if strings.TrimSpace(req.Question) == "" {
		return model.AnalyzeResult{}, status.Error(codes.InvalidArgument, "question is required")
	}

	steps := make([]model.ToolStep, 0, 2)
	profileObservation := "user profile is unavailable"
	if w.userClient != nil && strings.TrimSpace(req.UserID) != "" {
		profile, err := w.userClient.GetUserProfile(ctx, &userv1.GetUserProfileRequest{
			UserId: req.UserID,
		})
		if err == nil {
			profileObservation = summarizeProfile(profile)
		}
	}
	steps = append(steps, model.ToolStep{
		Tool:        "get_user_profile",
		Observation: profileObservation,
	})

	if w.knowledgeClient == nil {
		return model.AnalyzeResult{}, status.Error(codes.FailedPrecondition, "knowledge service client is not configured")
	}

	searchResp, err := w.knowledgeClient.SearchKnowledge(ctx, &knowledgev1.SearchKnowledgeRequest{
		Query: req.Question,
		TopK:  normalizeTopK(w.topK),
	})
	if err != nil {
		return model.AnalyzeResult{}, err
	}

	knowledgeObservation := summarizeKnowledge(searchResp.GetChunks())
	steps = append(steps, model.ToolStep{
		Tool:        "search_knowledge",
		Observation: knowledgeObservation,
	})

	return model.AnalyzeResult{
		Mode:   ChainName,
		Answer: buildAnswer(req.Question, profileObservation, knowledgeObservation),
		Steps:  steps,
	}, nil
}

func summarizeProfile(profile *userv1.GetUserProfileResponse) string {
	if profile == nil {
		return "user profile is unavailable"
	}

	parts := make([]string, 0, 3)
	if stage := strings.TrimSpace(profile.GetCurrentStage()); stage != "" {
		parts = append(parts, "current stage: "+stage)
	}
	if len(profile.GetStrengths()) > 0 {
		parts = append(parts, "strengths: "+strings.Join(profile.GetStrengths(), ", "))
	}
	if len(profile.GetWeakTopics()) > 0 {
		parts = append(parts, "weak topics: "+strings.Join(profile.GetWeakTopics(), ", "))
	}
	if len(parts) == 0 {
		return "user profile is available but sparse"
	}
	return strings.Join(parts, "; ")
}

func summarizeKnowledge(chunks []*knowledgev1.KnowledgeChunk) string {
	if len(chunks) == 0 {
		return "no relevant knowledge chunks were retrieved"
	}

	first := chunks[0]
	return fmt.Sprintf("retrieved %d chunks; top source: %s", len(chunks), first.GetDocumentTitle())
}

func buildAnswer(question, profileObservation, knowledgeObservation string) string {
	_ = prompts.ReActSystemPrompt
	return fmt.Sprintf(
		"Based on your current profile and the retrieved learning materials, my recommendation for %q is to prioritize the area with the clearest weakness signal first. Profile observation: %s. Knowledge observation: %s.",
		question,
		profileObservation,
		knowledgeObservation,
	)
}

func normalizeTopK(topK int32) int32 {
	if topK <= 0 {
		return 3
	}
	return topK
}
