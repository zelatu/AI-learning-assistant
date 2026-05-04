package router

import (
	"fmt"
	"strings"

	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/workflow/plan"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/workflow/qa"
	"github.com/gujiahao/ai-learning-assistant/services/agent-service/internal/workflow/react"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Router struct{}

func New() *Router {
	return &Router{}
}

func (r *Router) Resolve(mode string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(mode))
	if normalized == "" {
		return qa.ChainName, nil
	}

	switch normalized {
	case qa.ChainName:
		return qa.ChainName, nil
	case plan.ChainName, react.ChainName:
		return "", status.Errorf(codes.Unimplemented, "mode %q is not implemented in agent-service MVP", normalized)
	default:
		return "", status.Errorf(codes.InvalidArgument, "unsupported mode %q", mode)
	}
}

func UnsupportedRPC(method string) error {
	return status.Error(codes.Unimplemented, fmt.Sprintf("%s is not implemented in agent-service MVP", method))
}
