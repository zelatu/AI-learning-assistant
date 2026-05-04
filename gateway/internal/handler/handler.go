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
	auth      *service.AuthService
	agent     *service.AgentService
	knowledge *service.KnowledgeService
}

func New(auth *service.AuthService, agent *service.AgentService, knowledge *service.KnowledgeService) *Handler {
	return &Handler{
		auth:      auth,
		agent:     agent,
		knowledge: knowledge,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		authGroup := api.Group("/auth")
		authGroup.POST("/register", h.register)
		authGroup.POST("/login", h.login)
		authGroup.GET("/me", middleware.RequireAuth(h.auth), h.me)

		api.POST("/chat", middleware.RequireAuth(h.auth), h.chat)
		api.POST("/analyze", middleware.RequireAuth(h.auth), h.analyze)
		api.POST("/plan", middleware.RequireAuth(h.auth), h.plan)
		api.GET("/profile", middleware.RequireAuth(h.auth), h.getProfile)
		api.PUT("/profile", middleware.RequireAuth(h.auth), h.updateProfile)

		knowledgeGroup := api.Group("/knowledge", middleware.RequireAuth(h.auth))
		knowledgeGroup.POST("/import", h.importKnowledge)
		knowledgeGroup.GET("/documents", h.listKnowledgeDocuments)
		knowledgeGroup.POST("/search", h.searchKnowledge)
		knowledgeGroup.GET("/documents/:documentID/chunks", h.getKnowledgeDocumentChunks)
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

func (h *Handler) chat(ctx *gin.Context) {
	userID := middleware.MustUserID(ctx)

	var req model.ChatRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	if req.Message == "" {
		response.Error(ctx, http.StatusBadRequest, 4001, "message is required")
		return
	}

	chatResponse, err := h.agent.Chat(ctx.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidChatMode) {
			response.Error(ctx, http.StatusBadRequest, 4001, "mode must be one of qa, react, or plan")
			return
		}

		response.Error(ctx, http.StatusBadGateway, 5003, "chat failed")
		return
	}

	response.OK(ctx, chatResponse)
}

func (h *Handler) analyze(ctx *gin.Context) {
	userID := middleware.MustUserID(ctx)

	var req model.AnalyzeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	if req.Question == "" {
		response.Error(ctx, http.StatusBadRequest, 4001, "question is required")
		return
	}

	analyzeResponse, err := h.agent.AnalyzeLearning(ctx.Request.Context(), userID, req)
	if err != nil {
		response.Error(ctx, http.StatusBadGateway, 5004, "analyze failed")
		return
	}

	response.OK(ctx, analyzeResponse)
}

func (h *Handler) plan(ctx *gin.Context) {
	userID := middleware.MustUserID(ctx)

	var req model.PlanRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	if req.Goal == "" {
		response.Error(ctx, http.StatusBadRequest, 4001, "goal is required")
		return
	}

	planResponse, err := h.agent.GeneratePlan(ctx.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidPlan) {
			response.Error(ctx, http.StatusBadRequest, 4001, "goal is required")
			return
		}

		response.Error(ctx, http.StatusBadGateway, 5005, "plan generation failed")
		return
	}

	response.OK(ctx, planResponse)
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

func (h *Handler) importKnowledge(ctx *gin.Context) {
	var req model.ImportKnowledgeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	if req.Title == "" || req.SourceType == "" {
		response.Error(ctx, http.StatusBadRequest, 4001, "title and source_type are required")
		return
	}

	documentID, err := h.knowledge.ImportDocument(ctx.Request.Context(), req)
	if err != nil {
		response.Error(ctx, http.StatusBadGateway, 5002, "knowledge import failed")
		return
	}

	response.OK(ctx, gin.H{
		"document_id": documentID,
	})
}

func (h *Handler) listKnowledgeDocuments(ctx *gin.Context) {
	var req model.ListKnowledgeDocumentsRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid query params")
		return
	}

	documents, err := h.knowledge.ListDocuments(ctx.Request.Context(), req)
	if err != nil {
		response.Error(ctx, http.StatusBadGateway, 5002, "knowledge list failed")
		return
	}

	response.OK(ctx, documents)
}

func (h *Handler) searchKnowledge(ctx *gin.Context) {
	var req model.SearchKnowledgeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, 4001, "invalid request body")
		return
	}

	if req.Query == "" {
		response.Error(ctx, http.StatusBadRequest, 4001, "query is required")
		return
	}

	searchResult, err := h.knowledge.SearchKnowledge(ctx.Request.Context(), req)
	if err != nil {
		response.Error(ctx, http.StatusBadGateway, 5002, "knowledge search failed")
		return
	}

	response.OK(ctx, searchResult)
}

func (h *Handler) getKnowledgeDocumentChunks(ctx *gin.Context) {
	documentID := ctx.Param("documentID")
	if documentID == "" {
		response.Error(ctx, http.StatusBadRequest, 4001, "documentID is required")
		return
	}

	chunks, err := h.knowledge.GetDocumentChunks(ctx.Request.Context(), documentID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, 4042, "knowledge document not found")
		return
	}

	response.OK(ctx, chunks)
}
