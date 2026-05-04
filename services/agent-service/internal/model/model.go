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
