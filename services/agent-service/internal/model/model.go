package model

type ChatRequest struct {
	UserID         string
	ConversationID string
	Mode           string
	Message        string
}

type Citation struct {
	DocumentTitle string
	Snippet       string
	OriginPath    string
}

type ChatResult struct {
	ConversationID string
	Mode           string
	Answer         string
	Citations      []Citation
}

type KnowledgeChunk struct {
	DocumentID    string
	DocumentTitle string
	Content       string
	Score         float64
	OriginPath    string
}

type ToolStep struct {
	Tool        string
	Observation string
}

type AnalyzeRequest struct {
	UserID   string
	Question string
}

type AnalyzeResult struct {
	Mode   string
	Answer string
	Steps  []ToolStep
}

type PlanRequest struct {
	UserID       string
	Goal         string
	DurationDays int32
}

type PlanItem struct {
	Day   int32
	Title string
	Tasks []string
}

type PlanResult struct {
	Summary string
	Items   []PlanItem
}
