package plan

import (
	"context"
	"fmt"
	"strings"

	userv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/user/v1"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/prompts"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const ChainName = "plan"

type Workflow struct {
	userClient userv1.UserServiceClient
}

func NewWorkflow(userClient userv1.UserServiceClient) *Workflow {
	return &Workflow{userClient: userClient}
}

func (w *Workflow) Run(ctx context.Context, req model.PlanRequest) (model.PlanResult, error) {
	goal := strings.TrimSpace(req.Goal)
	if goal == "" {
		return model.PlanResult{}, status.Error(codes.InvalidArgument, "goal is required")
	}

	duration := normalizeDuration(req.DurationDays)
	profile, _ := w.loadProfile(ctx, strings.TrimSpace(req.UserID))

	items := make([]model.PlanItem, 0, duration)
	for day := int32(1); day <= duration; day++ {
		items = append(items, model.PlanItem{
			Day:   day,
			Title: buildDayTitle(day, duration, profile),
			Tasks: buildDayTasks(day, duration, goal, profile),
		})
	}

	return model.PlanResult{
		Summary: buildSummary(goal, duration, profile),
		Items:   items,
	}, nil
}

type profileSnapshot struct {
	CurrentStage string
	Target       string
	Strengths    []string
	WeakTopics   []string
}

func (w *Workflow) loadProfile(ctx context.Context, userID string) (profileSnapshot, error) {
	if w.userClient == nil || userID == "" {
		return profileSnapshot{}, status.Error(codes.NotFound, "user profile is unavailable")
	}

	resp, err := w.userClient.GetUserProfile(ctx, &userv1.GetUserProfileRequest{UserId: userID})
	if err != nil {
		return profileSnapshot{}, err
	}

	return profileSnapshot{
		CurrentStage: strings.TrimSpace(resp.GetCurrentStage()),
		Target:       strings.TrimSpace(resp.GetTarget()),
		Strengths:    copyStrings(resp.GetStrengths()),
		WeakTopics:   copyStrings(resp.GetWeakTopics()),
	}, nil
}

func buildSummary(goal string, duration int32, profile profileSnapshot) string {
	_ = prompts.PlanSystemPrompt

	target := goal
	if profile.Target != "" {
		target = fmt.Sprintf("%s while staying aligned with your target: %s", goal, profile.Target)
	}

	if len(profile.WeakTopics) == 0 {
		return fmt.Sprintf("This %d-day plan focuses on %s, starting with fundamentals and ending with a compact review/demo pass.", duration, target)
	}

	return fmt.Sprintf("This %d-day plan focuses on %s, with early emphasis on weak topics: %s.", duration, target, strings.Join(profile.WeakTopics, ", "))
}

func buildDayTitle(day, duration int32, profile profileSnapshot) string {
	switch {
	case day == 1:
		return "Baseline and scope alignment"
	case day < duration:
		if len(profile.WeakTopics) > 0 {
			return "Targeted weak-topic practice"
		}
		return "Focused implementation sprint"
	default:
		return "Consolidation and demo rehearsal"
	}
}

func buildDayTasks(day, duration int32, goal string, profile profileSnapshot) []string {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		goal = "your learning goal"
	}

	switch {
	case day == 1:
		tasks := []string{
			"Clarify the exact output for " + goal,
			"List the concepts and code paths that currently block progress",
			"Set one measurable check for the end of the day",
		}
		if profile.CurrentStage != "" {
			tasks[0] = "Align " + goal + " with your current stage: " + profile.CurrentStage
		}
		return tasks
	case day < duration:
		focus := "grpc and service integration"
		if len(profile.WeakTopics) > 0 {
			focus = profile.WeakTopics[int((day-2)%int32(len(profile.WeakTopics)))]
		}
		return []string{
			"Study one focused slice of " + focus + " and write a short takeaway",
			"Implement or refine one small feature directly tied to " + goal,
			"Run a verification step and record what is still unclear",
		}
	default:
		review := "end-to-end demo flow"
		if len(profile.Strengths) > 0 {
			review = profile.Strengths[0] + " strengths plus the final demo flow"
		}
		return []string{
			"Review the highest-risk gaps for " + goal,
			"Run a compact rehearsal covering " + review,
			"Write the next iteration backlog based on the remaining friction",
		}
	}
}

func normalizeDuration(duration int32) int32 {
	if duration <= 0 {
		return 7
	}
	if duration > 14 {
		return 14
	}
	return duration
}

func copyStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
