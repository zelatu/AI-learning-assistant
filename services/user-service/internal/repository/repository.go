package repository

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/model"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	GetProfile(ctx context.Context, userID string) (model.UserProfile, error)
	UpsertProfile(ctx context.Context, profile model.UserProfile) (model.UserProfile, error)
	ListWeakTopics(ctx context.Context, userID string) ([]string, error)
	GetHomeworkProgress(ctx context.Context, userID string) (model.HomeworkProgress, error)
	SaveChatHistory(ctx context.Context, entry model.ChatHistoryEntry) error
}

type InMemoryUserRepository struct {
	mu               sync.RWMutex
	profiles         map[string]model.UserProfile
	homeworkProgress map[string]model.HomeworkProgress
	chatHistory      map[string][]model.ChatHistoryEntry
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	repo := &InMemoryUserRepository{
		profiles:         make(map[string]model.UserProfile),
		homeworkProgress: make(map[string]model.HomeworkProgress),
		chatHistory:      make(map[string][]model.ChatHistoryEntry),
	}

	repo.seed()
	return repo
}

func (r *InMemoryUserRepository) GetProfile(_ context.Context, userID string) (model.UserProfile, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	profile, ok := r.profiles[userID]
	if !ok {
		return model.UserProfile{}, ErrUserNotFound
	}

	return cloneProfile(profile), nil
}

func (r *InMemoryUserRepository) UpsertProfile(_ context.Context, profile model.UserProfile) (model.UserProfile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	profile = cloneProfile(profile)
	profile.Strengths = dedupeSorted(profile.Strengths)
	profile.WeakTopics = dedupeSorted(profile.WeakTopics)
	r.profiles[profile.UserID] = profile

	if progress, ok := r.homeworkProgress[profile.UserID]; ok {
		progress.Summary = buildProgressSummary(profile, progress)
		r.homeworkProgress[profile.UserID] = progress
	} else {
		r.homeworkProgress[profile.UserID] = model.HomeworkProgress{
			UserID:         profile.UserID,
			CompletedCount: 0,
			TotalCount:     0,
			Summary:        buildProgressSummary(profile, model.HomeworkProgress{UserID: profile.UserID}),
		}
	}

	return cloneProfile(profile), nil
}

func (r *InMemoryUserRepository) ListWeakTopics(_ context.Context, userID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	profile, ok := r.profiles[userID]
	if !ok {
		return nil, ErrUserNotFound
	}

	return append([]string(nil), profile.WeakTopics...), nil
}

func (r *InMemoryUserRepository) GetHomeworkProgress(_ context.Context, userID string) (model.HomeworkProgress, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	progress, ok := r.homeworkProgress[userID]
	if !ok {
		return model.HomeworkProgress{}, ErrUserNotFound
	}

	return progress, nil
}

func (r *InMemoryUserRepository) SaveChatHistory(_ context.Context, entry model.ChatHistoryEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.profiles[entry.UserID]; !ok {
		return ErrUserNotFound
	}

	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	r.chatHistory[entry.UserID] = append(r.chatHistory[entry.UserID], cloneChatEntry(entry))
	return nil
}

func (r *InMemoryUserRepository) seed() {
	profiles := []model.UserProfile{
		{
			UserID:       "demo-user",
			CurrentStage: "week-3-recursion",
			Strengths:    []string{"arrays", "basic python", "note taking"},
			WeakTopics:   []string{"recursion", "time complexity"},
			Target:       "finish the May interview prep sprint",
		},
		{
			UserID:       "student-001",
			CurrentStage: "linear-algebra-review",
			Strengths:    []string{"derivatives", "python syntax"},
			WeakTopics:   []string{"matrix multiplication", "proof writing"},
			Target:       "stabilize weekly homework completion above 90%",
		},
	}

	progress := []model.HomeworkProgress{
		{
			UserID:         "demo-user",
			CompletedCount: 3,
			TotalCount:     5,
		},
		{
			UserID:         "student-001",
			CompletedCount: 7,
			TotalCount:     8,
		},
	}

	for _, profile := range profiles {
		r.profiles[profile.UserID] = cloneProfile(profile)
	}

	for _, item := range progress {
		profile := r.profiles[item.UserID]
		item.Summary = buildProgressSummary(profile, item)
		r.homeworkProgress[item.UserID] = item
	}
}

func buildProgressSummary(profile model.UserProfile, progress model.HomeworkProgress) string {
	if len(profile.WeakTopics) == 0 {
		return "Homework tracking started; no weak topics identified yet."
	}

	return "Completed " + itoa(progress.CompletedCount) + " of " + itoa(progress.TotalCount) +
		" homework tasks; prioritize " + profile.WeakTopics[0] + " next."
}

func cloneProfile(profile model.UserProfile) model.UserProfile {
	profile.Strengths = append([]string(nil), profile.Strengths...)
	profile.WeakTopics = append([]string(nil), profile.WeakTopics...)
	return profile
}

func cloneChatEntry(entry model.ChatHistoryEntry) model.ChatHistoryEntry {
	return model.ChatHistoryEntry{
		UserID:         entry.UserID,
		ConversationID: entry.ConversationID,
		Mode:           entry.Mode,
		Question:       entry.Question,
		Answer:         entry.Answer,
		CreatedAt:      entry.CreatedAt,
	}
}

func dedupeSorted(items []string) []string {
	if len(items) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}

	sort.Strings(out)
	return out
}

func itoa(value int32) string {
	return strconv.FormatInt(int64(value), 10)
}
