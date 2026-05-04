package server

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/config"
	agentv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/agent/v1"
	"google.golang.org/grpc"
)

type GRPCServer struct {
	cfg        config.Config
	grpcServer *grpc.Server
}

func New(cfg config.Config, agentService agentv1.AgentServiceServer) *GRPCServer {
	grpcServer := grpc.NewServer()
	agentv1.RegisterAgentServiceServer(grpcServer, agentService)

	return &GRPCServer{
		cfg:        cfg,
		grpcServer: grpcServer,
	}
}

func (s *GRPCServer) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", s.cfg.GRPCAddress())
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.cfg.GRPCAddress(), err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- s.grpcServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		s.grpcServer.GracefulStop()
		serveErr := <-errCh
		if serveErr != nil && !errors.Is(serveErr, grpc.ErrServerStopped) {
			return fmt.Errorf("stop grpc server: %w", serveErr)
		}
		return nil
	case serveErr := <-errCh:
		if serveErr != nil && !errors.Is(serveErr, grpc.ErrServerStopped) {
			return fmt.Errorf("serve grpc server: %w", serveErr)
		}
		return nil
	}
}

func (s *GRPCServer) Describe() string {
	return fmt.Sprintf("%s gRPC server listening on %s", s.cfg.AppName, s.cfg.GRPCAddress())
}
