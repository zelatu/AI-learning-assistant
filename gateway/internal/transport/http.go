package transport

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/config"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/handler"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/middleware"
)

type HTTPServer struct {
	addr   string
	router *gin.Engine
}

func NewHTTPServer(cfg config.Config, h *handler.Handler) *HTTPServer {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(func(ctx *gin.Context) {
		ctx.Header("Access-Control-Allow-Origin", "*")
		ctx.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
		ctx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		if ctx.Request.Method == http.MethodOptions {
			ctx.Status(http.StatusNoContent)
			ctx.Abort()
			return
		}
		ctx.Next()
	})

	router.GET("/healthz", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	h.RegisterRoutes(router)

	return &HTTPServer{
		addr:   ":" + cfg.HTTPPort,
		router: router,
	}
}

func (s *HTTPServer) Addr() string {
	return s.addr
}

func (s *HTTPServer) Describe() string {
	return fmt.Sprintf("gateway listening on %s", s.addr)
}

func (s *HTTPServer) Start() error {
	return s.router.Run(s.addr)
}
