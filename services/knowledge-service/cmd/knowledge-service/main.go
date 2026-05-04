package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/chunking"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/config"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/embedding"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/handler"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/ingestion"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/repository"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/retrieval"
	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/server"
)

func main() {
	loadDotEnv()
	cfg := config.Default()
	baseRepo := repository.NewInMemoryKnowledgeRepository()
	var repo repository.KnowledgeRepository = baseRepo
	if cfg.QdrantEnabled {
		repo = repository.NewQdrantRepository(baseRepo, cfg.QdrantURL, cfg.QdrantCollection)
	}
	chunker := chunking.New(cfg.ChunkSize, cfg.ChunkOverlap)
	embedder := embedding.NewClient(embedding.Config{
		Provider: cfg.EmbeddingProvider,
		APIKey:   cfg.DashScopeAPIKey,
		Endpoint: cfg.DashScopeEndpoint,
		Model:    cfg.DashScopeModel,
	})
	ingestionService := ingestion.NewService(repo, chunker, embedder)
	retrievalService := retrieval.NewService(repo, embedder)
	knowledgeHandler := handler.NewKnowledgeServiceHandler(repo, ingestionService, retrievalService, cfg.SeedDemoData)
	grpcServer := server.New(cfg, knowledgeHandler)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("%s", grpcServer.Describe())
	if err := grpcServer.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
