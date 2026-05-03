package server

import (
	"fmt"

	"github.com/gujiahao/ai-learning-assistant/services/knowledge-service/internal/config"
)

type GRPCServer struct {
	name string
	addr string
}

func New(cfg config.Config) GRPCServer {
	return GRPCServer{
		name: cfg.AppName,
		addr: ":" + cfg.GRPCPort,
	}
}

func (s GRPCServer) Describe() string {
	return fmt.Sprintf("%s placeholder gRPC server on %s", s.name, s.addr)
}
