package transport

import (
	"fmt"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/config"
)

type HTTPServer struct {
	addr string
}

func NewHTTPServer(cfg config.Config) HTTPServer {
	return HTTPServer{addr: ":" + cfg.HTTPPort}
}

func (s HTTPServer) Addr() string {
	return s.addr
}

func (s HTTPServer) Describe() string {
	return fmt.Sprintf("gateway placeholder listening on %s", s.addr)
}
