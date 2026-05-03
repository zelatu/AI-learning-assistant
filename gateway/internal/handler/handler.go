package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/middleware"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/model"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/service"
	"github.com/gujiahao/ai-learning-assistant/gateway/pkg/response"
)

type Handler struct {
	auth *service.AuthService
}

func New(auth *service.AuthService) *Handler {
	return &Handler{auth: auth}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		authGroup := api.Group("/auth")
		authGroup.POST("/register", h.register)
		authGroup.POST("/login", h.login)
		authGroup.GET("/me", middleware.RequireAuth(h.auth), h.me)

		api.GET("/profile", middleware.RequireAuth(h.auth), h.getProfile)
		api.PUT("/profile", middleware.RequireAuth(h.auth), h.updateProfile)
	}
}

func (h *Handler) register(ctx *gin.Context) {
	var req model.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" || req.Nickname == "" {
		response.Error(ctx, http.StatusBadRequest, 4001, "username, password, and nickname are required")
		return
	}

	userID, err := h.auth.Register(req)
	if err != nil {
		if errors.Is(err, service.ErrUserExists) {
			response.Error(ctx, http.StatusConflict, 4001, "user already exists")
			return
		}

		response.Error(ctx, http.StatusInternalServerError, 5001, "register failed")
		return
	}

	response.OK(ctx, gin.H{
		"user_id": userID,
	})
}

func (h *Handler) login(ctx *gin.Context) {
	var req model.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	result, err := h.auth.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			response.Error(ctx, http.StatusUnauthorized, 4002, "invalid username or password")
			return
		}

		response.Error(ctx, http.StatusInternalServerError, 5001, "login failed")
		return
	}

	response.OK(ctx, result)
}

func (h *Handler) me(ctx *gin.Context) {
	userID := middleware.MustUserID(ctx)
	user, err := h.auth.GetUser(userID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, 4041, "user not found")
		return
	}

	response.OK(ctx, user)
}

func (h *Handler) getProfile(ctx *gin.Context) {
	userID := middleware.MustUserID(ctx)
	profile, err := h.auth.GetProfile(userID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, 4041, "profile not found")
		return
	}

	response.OK(ctx, profile)
}

func (h *Handler) updateProfile(ctx *gin.Context) {
	userID := middleware.MustUserID(ctx)

	var req model.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	profile, err := h.auth.UpdateProfile(userID, req)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, 4041, "profile not found")
		return
	}

	response.OK(ctx, profile)
}
