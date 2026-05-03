package service

import (
	"context"
	"strings"
	"time"

	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func New(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetUserProfile(ctx context.Context, userID string) (model.UserProfile, error) {
	return s.repo.GetProfile(ctx, normalizeRequired(userID))
}

func (s *UserService) UpdateUserProfile(ctx context.Context, profile model.UserProfile) (model.UserProfile, error) {
	profile.UserID = normalizeRequired(profile.UserID)
	profile.CurrentStage = strings.TrimSpace(profile.CurrentStage)
	profile.Target = strings.TrimSpace(profile.Target)
	profile.Strengths = sanitizeStrings(profile.Strengths)
	profile.WeakTopics = sanitizeStrings(profile.WeakTopics)
	return s.repo.UpsertProfile(ctx, profile)
}

func (s *UserService) ListWeakTopics(ctx context.Context, userID string) ([]string, error) {
	return s.repo.ListWeakTopics(ctx, normalizeRequired(userID))
}

func (s *UserService) GetHomeworkProgress(ctx context.Context, userID string) (model.HomeworkProgress, error) {
	return s.repo.GetHomeworkProgress(ctx, normalizeRequired(userID))
}

func (s *UserService) SaveChatHistory(ctx context.Context, entry model.ChatHistoryEntry) error {
	entry.UserID = normalizeRequired(entry.UserID)
	entry.ConversationID = strings.TrimSpace(entry.ConversationID)
	entry.Mode = strings.TrimSpace(entry.Mode)
	entry.Question = strings.TrimSpace(entry.Question)
	entry.Answer = strings.TrimSpace(entry.Answer)
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	return s.repo.SaveChatHistory(ctx, entry)
}

func normalizeRequired(value string) string {
	return strings.TrimSpace(value)
}

func sanitizeStrings(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
