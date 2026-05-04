package main

import (
	"log"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/client"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/config"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/handler"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/service"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/transport"
)

func main() {
	loadDotEnv()
	cfg := config.Default()

	authService, err := service.Default(cfg)
	if err != nil {
		log.Fatalf("init auth service: %v", err)
	}

	agentClient, err := client.NewGRPCAgentClient(cfg.AgentGRPC)
	if err != nil {
		log.Fatalf("agent grpc unavailable: %v", err)
	}
	defer func() {
		if closeErr := agentClient.Close(); closeErr != nil {
			log.Printf("close agent client: %v", closeErr)
		}
	}()

	var knowledgeClient client.KnowledgeClient
	knowledgeClient, err = client.NewGRPCKnowledgeClient(cfg.KnowledgeGRPC)
	if err != nil {
		log.Printf("knowledge grpc unavailable, falling back to stub client: %v", err)
		knowledgeClient = client.NewFallbackStubKnowledgeClient(client.Stub("knowledge-service", cfg.KnowledgeGRPC))
	}
	defer func() {
		if closeErr := knowledgeClient.Close(); closeErr != nil {
			log.Printf("close knowledge client: %v", closeErr)
		}
	}()

	agentService := service.NewAgent(agentClient)
	knowledgeService := service.NewKnowledge(knowledgeClient)

	server := transport.NewHTTPServer(cfg, handler.New(authService, agentService, knowledgeService))
	log.Printf("starting %s on %s", cfg.AppName, server.Addr())

	if err := server.Start(); err != nil {
		log.Fatalf("start gateway: %v", err)
	}
}
