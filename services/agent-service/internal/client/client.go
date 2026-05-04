package client

import (
	"context"
	"fmt"
	"time"

	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/config"
	knowledgev1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/knowledge/v1"
	userv1 "github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/gen/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Dependencies struct {
	KnowledgeClient knowledgev1.KnowledgeServiceClient
	UserClient      userv1.UserServiceClient

	knowledgeConn *grpc.ClientConn
	userConn      *grpc.ClientConn
}

func NewDependencies(ctx context.Context, cfg config.Config) (*Dependencies, error) {
	knowledgeConn, err := dial(ctx, cfg.KnowledgeServiceAddress, cfg.RequestTimeoutSeconds)
	if err != nil {
		return nil, fmt.Errorf("dial knowledge service: %w", err)
	}

	deps := &Dependencies{
		KnowledgeClient: knowledgev1.NewKnowledgeServiceClient(knowledgeConn),
		knowledgeConn:   knowledgeConn,
	}

	if cfg.UserServiceAddress != "" {
		userConn, userErr := dial(ctx, cfg.UserServiceAddress, cfg.RequestTimeoutSeconds)
		if userErr == nil {
			deps.UserClient = userv1.NewUserServiceClient(userConn)
			deps.userConn = userConn
		}
	}

	return deps, nil
}

func (d *Dependencies) Close() error {
	var firstErr error

	if d.userConn != nil {
		if err := d.userConn.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	if d.knowledgeConn != nil {
		if err := d.knowledgeConn.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}

func dial(ctx context.Context, address string, timeoutSeconds int) (*grpc.ClientConn, error) {
	timeout := time.Duration(timeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 8 * time.Second
	}

	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, err := grpc.DialContext(
		dialCtx,
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, err
	}

	return conn, nil
}
