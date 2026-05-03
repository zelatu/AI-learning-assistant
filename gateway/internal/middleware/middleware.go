package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/service"
	"github.com/gujiahao/ai-learning-assistant/gateway/pkg/response"
)

const (
	contextUserIDKey    = "user_id"
	contextRequestIDKey = "request_id"
)

func RequestID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestID := ctx.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}

		ctx.Set(contextRequestIDKey, requestID)
		ctx.Writer.Header().Set("X-Request-ID", requestID)
		ctx.Next()
	}
}

func RequireAuth(auth *service.AuthService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if header == "" {
			response.Error(ctx, http.StatusUnauthorized, 4002, "missing authorization header")
			ctx.Abort()
			return
		}

		rawToken := strings.TrimPrefix(header, "Bearer ")
		if rawToken == header {
			response.Error(ctx, http.StatusUnauthorized, 4002, "invalid authorization header")
			ctx.Abort()
			return
		}

		claims, err := auth.ParseToken(rawToken)
		if err != nil {
			response.Error(ctx, http.StatusUnauthorized, 4002, "invalid or expired token")
			ctx.Abort()
			return
		}

		ctx.Set(contextUserIDKey, claims.UserID)
		ctx.Next()
	}
}

func MustUserID(ctx *gin.Context) string {
	value, _ := ctx.Get(contextUserIDKey)
	userID, _ := value.(string)
	return userID
}
