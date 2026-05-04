package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppName        string
	HTTPPort       string
	JWTSecret      string
	JWTExpireHours int
	AgentGRPC      string
	KnowledgeGRPC  string
}

func Default() Config {
	return Config{
		AppName:        envOrDefault("APP_NAME", "gateway"),
		HTTPPort:       envOrDefault("HTTP_PORT", "8080"),
		JWTSecret:      envOrDefault("JWT_SECRET", "dev-secret"),
		JWTExpireHours: envOrDefaultInt("JWT_EXPIRE_HOURS", 24),
		AgentGRPC:      envOrDefault("AGENT_SERVICE_GRPC_ADDR", "localhost:9093"),
		KnowledgeGRPC:  envOrDefault("KNOWLEDGE_SERVICE_GRPC_ADDR", "localhost:9092"),
	}
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func envOrDefaultInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
