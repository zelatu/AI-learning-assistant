package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/client"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/config"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/handler"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/runtime"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/server"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/workflow/qa"
)

func main() {
	cfg := config.Default()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	deps, err := client.NewDependencies(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if closeErr := deps.Close(); closeErr != nil {
			log.Printf("close dependencies: %v", closeErr)
		}
	}()

	workflow := qa.NewWorkflow(deps.KnowledgeClient, cfg.SearchTopK)
	app := runtime.New(cfg, deps, workflow)
	agentHandler := handler.New(app)
	grpcServer := server.New(cfg, agentHandler)

	log.Printf("%s", grpcServer.Describe())
	if err := grpcServer.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
