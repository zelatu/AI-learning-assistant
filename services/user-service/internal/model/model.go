package model

type UserProfile struct {
	UserID       string
	CurrentStage string
	Strengths    []string
	WeakTopics   []string
	Target       string
}
