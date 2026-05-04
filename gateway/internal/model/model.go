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

type ChatRequest struct {
	Mode           string `json:"mode"`
	Message        string `json:"message"`
	ConversationID string `json:"conversation_id"`
	Stream         bool   `json:"stream"`
}

type Citation struct {
	DocumentTitle string `json:"documentTitle"`
	Snippet       string `json:"snippet"`
	OriginPath    string `json:"originPath"`
}

type ChatResponse struct {
	ConversationID string     `json:"conversation_id"`
	Mode           string     `json:"mode"`
	Answer         string     `json:"answer"`
	Citations      []Citation `json:"citations"`
}

type AnalyzeRequest struct {
	Question string `json:"question"`
}

type ToolStep struct {
	Tool        string `json:"tool"`
	Observation string `json:"observation"`
}

type AnalyzeResponse struct {
	Mode   string     `json:"mode"`
	Answer string     `json:"answer"`
	Steps  []ToolStep `json:"steps"`
}

type PlanRequest struct {
	Goal         string `json:"goal"`
	DurationDays int32  `json:"duration_days"`
}

type PlanItem struct {
	Day   int32    `json:"day"`
	Title string   `json:"title"`
	Tasks []string `json:"tasks"`
}

type PlanResponse struct {
	Summary string     `json:"summary"`
	Items   []PlanItem `json:"items"`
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

type ImportKnowledgeRequest struct {
	Title      string   `json:"title"`
	SourceType string   `json:"source_type"`
	Content    string   `json:"content"`
	Tags       []string `json:"tags"`
	OriginPath string   `json:"origin_path"`
}

type KnowledgeDocument struct {
	DocumentID string   `json:"document_id"`
	Title      string   `json:"title"`
	SourceType string   `json:"source_type"`
	Tags       []string `json:"tags"`
}

type KnowledgeChunk struct {
	ChunkID       string  `json:"chunk_id"`
	DocumentID    string  `json:"document_id"`
	DocumentTitle string  `json:"document_title"`
	Content       string  `json:"content"`
	Score         float64 `json:"score"`
	OriginPath    string  `json:"origin_path"`
}

type ListKnowledgeDocumentsRequest struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}

type PageResponse struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

type ListKnowledgeDocumentsResponse struct {
	Items []KnowledgeDocument `json:"items"`
	Page  PageResponse        `json:"page"`
}

type SearchKnowledgeRequest struct {
	Query string   `json:"query"`
	TopK  int      `json:"top_k"`
	Tags  []string `json:"tags"`
}

type SearchKnowledgeResponse struct {
	Chunks []KnowledgeChunk `json:"chunks"`
}

type GetDocumentChunksResponse struct {
	Chunks []KnowledgeChunk `json:"chunks"`
}
