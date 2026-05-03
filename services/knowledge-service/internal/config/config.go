package config

import (
	"fmt"
	"os"
)

type Config struct {
	AppName           string
	GRPCPort          string
	ChunkSize         int
	ChunkOverlap      int
	EmbeddingProvider string
	DashScopeAPIKey   string
	DashScopeEndpoint string
	DashScopeModel    string
	SeedDemoData      bool
	QdrantEnabled     bool
	QdrantURL         string
	QdrantCollection  string
}

func Default() Config {
	return Config{
		AppName:           getenv("KNOWLEDGE_SERVICE_APP_NAME", "knowledge-service"),
		GRPCPort:          getenv("KNOWLEDGE_SERVICE_GRPC_PORT", "9092"),
		ChunkSize:         getenvInt("KNOWLEDGE_CHUNK_SIZE", 900),
		ChunkOverlap:      getenvInt("KNOWLEDGE_CHUNK_OVERLAP", 150),
		EmbeddingProvider: getenv("KNOWLEDGE_EMBEDDING_PROVIDER", "stub"),
		DashScopeAPIKey:   os.Getenv("DASHSCOPE_API_KEY"),
		DashScopeEndpoint: getenv("DASHSCOPE_EMBEDDING_ENDPOINT", "https://dashscope.aliyuncs.com/api/v1/services/embeddings/text-embedding/text-embedding"),
		DashScopeModel:    getenv("DASHSCOPE_EMBEDDING_MODEL", "text-embedding-v4"),
		SeedDemoData:      getenvBool("KNOWLEDGE_SEED_DEMO_DATA", true),
		QdrantEnabled:     getenvBool("KNOWLEDGE_QDRANT_ENABLED", false),
		QdrantURL:         getenv("KNOWLEDGE_QDRANT_URL", "http://localhost:6333"),
		QdrantCollection:  getenv("KNOWLEDGE_QDRANT_COLLECTION", "knowledge_chunks"),
	}
}

func (c Config) GRPCAddress() string {
	return ":" + c.GRPCPort
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		var parsed int
		_, err := fmt.Sscanf(value, "%d", &parsed)
		if err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "1" || value == "true" || value == "TRUE" || value == "True"
	}
	return fallback
}
