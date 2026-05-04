package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/config"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/handler"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/repository"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/server"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/service"
)

func main() {
	loadDotEnv()
	cfg := config.Default()
	repo := repository.NewInMemoryUserRepository()
	userService := service.New(repo)
	userHandler := handler.NewUserServiceHandler(userService)
	grpcServer := server.New(cfg, userHandler)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("%s", grpcServer.Describe())
	if err := grpcServer.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
