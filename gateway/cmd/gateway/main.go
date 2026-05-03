package main

import (
	"fmt"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/config"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/transport"
	"github.com/gujiahao/ai-learning-assistant/gateway/pkg/logger"
)

func main() {
	cfg := config.Default()
	server := transport.NewHTTPServer(cfg)
	log := logger.New(cfg.AppName)

	log.Printf("starting %s on %s", cfg.AppName, server.Addr())
	fmt.Println(server.Describe())
}
