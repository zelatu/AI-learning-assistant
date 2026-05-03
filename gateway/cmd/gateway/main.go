package main

import (
	"log"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/config"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/handler"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/service"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/transport"
)

func main() {
	cfg := config.Default()

	authService, err := service.Default(cfg)
	if err != nil {
		log.Fatalf("init auth service: %v", err)
	}

	server := transport.NewHTTPServer(cfg, handler.New(authService))
	log.Printf("starting %s on %s", cfg.AppName, server.Addr())

	if err := server.Start(); err != nil {
		log.Fatalf("start gateway: %v", err)
	}
}
