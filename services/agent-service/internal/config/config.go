package config

import (
	"fmt"
	"os"
)

type Config struct {
	AppName                 string
	GRPCPort                string
	KnowledgeServiceAddress string
	UserServiceAddress      string
	SearchTopK              int32
	RequestTimeoutSeconds   int
	PersistChatHistory      bool
}

func Default() Config {
	return Config{
		AppName:                 getenv("AGENT_SERVICE_APP_NAME", "agent-service"),
		GRPCPort:                getenv("AGENT_SERVICE_GRPC_PORT", "9093"),
		KnowledgeServiceAddress: getenv("KNOWLEDGE_SERVICE_ADDRESS", "127.0.0.1:9092"),
		UserServiceAddress:      getenv("USER_SERVICE_ADDRESS", "127.0.0.1:9091"),
		SearchTopK:              int32(getenvInt("AGENT_QA_TOP_K", 3)),
		RequestTimeoutSeconds:   getenvInt("AGENT_REQUEST_TIMEOUT_SECONDS", 8),
		PersistChatHistory:      getenvBool("AGENT_PERSIST_CHAT_HISTORY", true),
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
		if _, err := fmt.Sscanf(value, "%d", &parsed); err == nil && parsed > 0 {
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
