package services

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/LasithRanahewa/h2go/internal/config"
	"github.com/LasithRanahewa/h2go/internal/models"
	"github.com/LasithRanahewa/h2go/internal/repository"
)

type UserService struct {
	repo   *repository.DynamoDBRepository
	logger *slog.Logger
}

func NewUserService(repo *repository.DynamoDBRepository, logger *slog.Logger) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
	}
}

func (s *UserService) GetProfile(ctx context.Context, userID string) (*models.UserProfile, error) {
	return s.repo.GetUserProfile(ctx, userID)
}

func (s *UserService) GetGoal(ctx context.Context, userID string) int {
	profile, err := s.repo.GetUserProfile(ctx, userID)
	if err != nil {
		s.logger.Error("failed to get user goal", "error", err)
		return config.Get().DefaultGoalML
	}
	return profile.GoalML
}

func (s *UserService) SetGoal(ctx context.Context, userID, name string, goalML int) error {
	cfg := config.Get()

	if goalML < cfg.MinGoalML || goalML > cfg.MaxGoalML {
		return fmt.Errorf("goal must be between %d and %d ml", cfg.MinGoalML, cfg.MaxGoalML)
	}

	profile, _ := s.repo.GetUserProfile(ctx, userID)
	profile.PK = "USER#" + userID
	profile.SK = "PROFILE"
	profile.GoalML = goalML
	profile.Phone = userID

	if name != "" && profile.Name == "" {
		profile.Name = name
	}

	return s.repo.SaveUserProfile(ctx, profile)
}

func (s *UserService) ResetGoal(ctx context.Context, userID string) error {
	profile, _ := s.repo.GetUserProfile(ctx, userID)
	profile.PK = "USER#" + userID
	profile.SK = "PROFILE"
	profile.GoalML = config.Get().DefaultGoalML

	return s.repo.SaveUserProfile(ctx, profile)
}

func (s *UserService) UpdateName(ctx context.Context, userID, name string) error {
	profile, _ := s.repo.GetUserProfile(ctx, userID)
	if profile.Name == name {
		return nil
	}

	profile.PK = "USER#" + userID
	profile.SK = "PROFILE"
	profile.Name = name
	profile.Phone = userID

	return s.repo.SaveUserProfile(ctx, profile)
}