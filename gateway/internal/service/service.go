package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/gujiahao/ai-learning-assistant/gateway/internal/config"
	"github.com/gujiahao/ai-learning-assistant/gateway/internal/model"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserExists         = errors.New("user already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidChatMode    = errors.New("invalid chat mode")
	ErrInvalidAnalyze     = errors.New("invalid analyze request")
	ErrInvalidPlan        = errors.New("invalid plan request")
)

type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type AuthService struct {
	cfg            config.Config
	mu             sync.RWMutex
	usersByID      map[string]*model.UserRecord
	usersByName    map[string]*model.UserRecord
	nextUserNumber int
}

func Default(cfg config.Config) (*AuthService, error) {
	demoPasswordHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash demo password: %w", err)
	}

	demoUser := &model.UserRecord{
		ID:           "u_demo",
		Username:     "gujiahao",
		Nickname:     "顾佳豪",
		PasswordHash: string(demoPasswordHash),
		Profile: model.ProfileResponse{
			CurrentStage: "final-project-prep",
			Strengths:    []string{"前后端分离", "Go 后端", "工程化"},
			WeakTopics:   []string{"grpc", "微服务拆分", "eino 实战"},
			Target:       "训练营最终大作业",
		},
	}

	return &AuthService{
		cfg: cfg,
		usersByID: map[string]*model.UserRecord{
			demoUser.ID: demoUser,
		},
		usersByName: map[string]*model.UserRecord{
			demoUser.Username: demoUser,
		},
		nextUserNumber: 2,
	}, nil
}

func (s *AuthService) Register(input model.RegisterRequest) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.usersByName[input.Username]; exists {
		return "", ErrUserExists
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	userID := fmt.Sprintf("u_%03d", s.nextUserNumber)
	s.nextUserNumber++

	record := &model.UserRecord{
		ID:           userID,
		Username:     input.Username,
		Nickname:     input.Nickname,
		PasswordHash: string(passwordHash),
		Profile: model.ProfileResponse{
			CurrentStage: "onboarding",
			Strengths:    []string{},
			WeakTopics:   []string{},
			Target:       "训练营最终大作业",
		},
	}

	s.usersByID[userID] = record
	s.usersByName[input.Username] = record

	return userID, nil
}

func (s *AuthService) Login(input model.LoginRequest) (model.LoginResponse, error) {
	s.mu.RLock()
	record, exists := s.usersByName[input.Username]
	s.mu.RUnlock()
	if !exists {
		return model.LoginResponse{}, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(record.PasswordHash), []byte(input.Password)); err != nil {
		return model.LoginResponse{}, ErrInvalidCredentials
	}

	token, err := s.issueToken(record)
	if err != nil {
		return model.LoginResponse{}, err
	}

	return model.LoginResponse{
		Token: token,
		User: model.UserSummary{
			ID:       record.ID,
			Username: record.Username,
			Nickname: record.Nickname,
		},
	}, nil
}

func (s *AuthService) GetUser(userID string) (model.UserSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, exists := s.usersByID[userID]
	if !exists {
		return model.UserSummary{}, ErrUserNotFound
	}

	return model.UserSummary{
		ID:       record.ID,
		Username: record.Username,
		Nickname: record.Nickname,
	}, nil
}

func (s *AuthService) GetProfile(userID string) (model.ProfileResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, exists := s.usersByID[userID]
	if !exists {
		return model.ProfileResponse{}, ErrUserNotFound
	}

	return record.Profile, nil
}

func (s *AuthService) UpdateProfile(userID string, input model.UpdateProfileRequest) (model.ProfileResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	record, exists := s.usersByID[userID]
	if !exists {
		return model.ProfileResponse{}, ErrUserNotFound
	}

	record.Profile = model.ProfileResponse{
		CurrentStage: input.CurrentStage,
		Strengths:    append([]string(nil), input.Strengths...),
		WeakTopics:   append([]string(nil), input.WeakTopics...),
		Target:       input.Target,
	}

	return record.Profile, nil
}

func (s *AuthService) ParseToken(raw string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(raw, &Claims{}, func(token *jwt.Token) (any, error) {
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidCredentials
	}

	return claims, nil
}

func (s *AuthService) issueToken(record *model.UserRecord) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   record.ID,
		Username: record.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   record.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.cfg.JWTExpireHours) * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}
