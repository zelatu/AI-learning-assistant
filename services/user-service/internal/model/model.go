package model

import "time"

type UserProfile struct {
	UserID       string
	CurrentStage string
	Strengths    []string
	WeakTopics   []string
	Target       string
}

type HomeworkProgress struct {
	UserID         string
	CompletedCount int32
	TotalCount     int32
	Summary        string
}

type ChatHistoryEntry struct {
	UserID         string
	ConversationID string
	Mode           string
	Question       string
	Answer         string
	CreatedAt      time.Time
}
