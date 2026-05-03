package main

import (
	"fmt"

	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/config"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/server"
)

func main() {
	cfg := config.Default()
	svc := server.New(cfg)
	fmt.Println(svc.Describe())
}
