package handler

import (
	"context"
	"errors"
	"strings"

	commonv1 "github.com/gujiahao/ai-learning-assistant/services/user-service/internal/gen/common/v1"
	userv1 "github.com/gujiahao/ai-learning-assistant/services/user-service/internal/gen/user/v1"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/model"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/repository"
	"github.com/gujiahao/ai-learning-assistant/services/user-service/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserServiceHandler struct {
	userv1.UnimplementedUserServiceServer
	service *service.UserService
}

func NewUserServiceHandler(svc *service.UserService) *UserServiceHandler {
	return &UserServiceHandler{service: svc}
}

func (h *UserServiceHandler) GetUserProfile(ctx context.Context, req *userv1.GetUserProfileRequest) (*userv1.GetUserProfileResponse, error) {
	if strings.TrimSpace(req.GetUserId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	profile, err := h.service.GetUserProfile(ctx, req.GetUserId())
	if err != nil {
		return nil, mapError(err)
	}

	return profileToProto(profile), nil
}

func (h *UserServiceHandler) UpdateUserProfile(ctx context.Context, req *userv1.UpdateUserProfileRequest) (*userv1.UpdateUserProfileResponse, error) {
	if strings.TrimSpace(req.GetUserId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	profile, err := h.service.UpdateUserProfile(ctx, model.UserProfile{
		UserID:       req.GetUserId(),
		CurrentStage: req.GetCurrentStage(),
		Strengths:    req.GetStrengths(),
		WeakTopics:   req.GetWeakTopics(),
		Target:       req.GetTarget(),
	})
	if err != nil {
		return nil, mapError(err)
	}

	return &userv1.UpdateUserProfileResponse{
		Profile: profileToProto(profile),
	}, nil
}

func (h *UserServiceHandler) SaveChatHistory(ctx context.Context, req *userv1.SaveChatHistoryRequest) (*commonv1.Empty, error) {
	if strings.TrimSpace(req.GetUserId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	createdAt := req.GetCreatedAt()
	entry := model.ChatHistoryEntry{
		UserID:         req.GetUserId(),
		ConversationID: req.GetConversationId(),
		Mode:           req.GetMode(),
		Question:       req.GetQuestion(),
		Answer:         req.GetAnswer(),
	}
	if createdAt != nil {
		entry.CreatedAt = createdAt.AsTime()
	}

	if err := h.service.SaveChatHistory(ctx, entry); err != nil {
		return nil, mapError(err)
	}

	return &commonv1.Empty{}, nil
}

func (h *UserServiceHandler) ListWeakTopics(ctx context.Context, req *userv1.ListWeakTopicsRequest) (*userv1.ListWeakTopicsResponse, error) {
	if strings.TrimSpace(req.GetUserId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	topics, err := h.service.ListWeakTopics(ctx, req.GetUserId())
	if err != nil {
		return nil, mapError(err)
	}

	return &userv1.ListWeakTopicsResponse{
		WeakTopics: topics,
	}, nil
}

func (h *UserServiceHandler) GetHomeworkProgress(ctx context.Context, req *userv1.GetHomeworkProgressRequest) (*userv1.GetHomeworkProgressResponse, error) {
	if strings.TrimSpace(req.GetUserId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	progress, err := h.service.GetHomeworkProgress(ctx, req.GetUserId())
	if err != nil {
		return nil, mapError(err)
	}

	return &userv1.GetHomeworkProgressResponse{
		UserId:         progress.UserID,
		CompletedCount: progress.CompletedCount,
		TotalCount:     progress.TotalCount,
		Summary:        progress.Summary,
	}, nil
}

func profileToProto(profile model.UserProfile) *userv1.GetUserProfileResponse {
	return &userv1.GetUserProfileResponse{
		UserId:       profile.UserID,
		CurrentStage: profile.CurrentStage,
		Strengths:    append([]string(nil), profile.Strengths...),
		WeakTopics:   append([]string(nil), profile.WeakTopics...),
		Target:       profile.Target,
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, repository.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
	case err == nil:
		return nil
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
