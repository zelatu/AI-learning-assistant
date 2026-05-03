package model

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserSummary struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

type LoginResponse struct {
	Token string      `json:"token"`
	User  UserSummary `json:"user"`
}

type ProfileResponse struct {
	CurrentStage string   `json:"current_stage"`
	Strengths    []string `json:"strengths"`
	WeakTopics   []string `json:"weak_topics"`
	Target       string   `json:"target"`
}

type UpdateProfileRequest struct {
	Strengths    []string `json:"strengths"`
	WeakTopics   []string `json:"weak_topics"`
	Target       string   `json:"target"`
	CurrentStage string   `json:"current_stage"`
}

type UserRecord struct {
	ID           string
	Username     string
	Nickname     string
	PasswordHash string
	Profile      ProfileResponse
}
