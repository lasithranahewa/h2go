package services

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/LasithRanahewa/h2go/internal/models"
	"github.com/LasithRanahewa/h2go/internal/repository"
	"github.com/LasithRanahewa/h2go/internal/utils"
)

type IntakeService struct {
	repo        *repository.DynamoDBRepository
	userService *UserService
	logger      *slog.Logger
}

func NewIntakeService(repo *repository.DynamoDBRepository, userService *UserService, logger *slog.Logger) *IntakeService {
	return &IntakeService{
		repo:        repo,
		userService: userService,
		logger:      logger,
	}
}

type IntakeResult struct {
	AmountLogged int
	TotalToday   int
	Goal         int
	Percentage   int
	Remaining    int
}

func (s *IntakeService) LogIntake(ctx context.Context, userID string, amountML int) (*IntakeResult, error) {
	record := models.NewIntakeRecord(userID, amountML, "whatsapp")

	if err := s.repo.SaveIntake(ctx, record); err != nil {
		return nil, fmt.Errorf("failed to save intake: %w", err)
	}

	s.logger.Info("intake logged", "userID", userID, "amount", amountML)

	return s.GetProgress(ctx, userID)
}

func (s *IntakeService) GetProgress(
	ctx context.Context,
	userID string,
) (*IntakeResult, error) {

	now := time.Now().In(utils.Colombo)
	today := now.Format("2006-01-02")

	total, err := s.repo.GetDailyTotal(ctx, userID, today)
	if err != nil {
		return nil, err
	}

	goal := s.userService.GetGoal(ctx, userID)
	percentage := utils.CalculatePercentage(total, goal)

	remaining := goal - total
	if remaining < 0 {
		remaining = 0
	}

	return &IntakeResult{
		TotalToday: total,
		Goal:       goal,
		Percentage: percentage,
		Remaining:  remaining,
	}, nil
}

func (s *IntakeService) BuildProgressMessage(result *IntakeResult, logged int) string {
	bar := utils.BuildProgressBar(result.Percentage)

	if logged > 0 {
		if result.Percentage >= 100 {
			return fmt.Sprintf("✅ *+%dml logged!*\n\n%s %d%%\n💧 %dml / %dml\n\n🎉 *Goal achieved!* Great job!",
				logged, bar, result.Percentage, result.TotalToday, result.Goal)
		}
		return fmt.Sprintf("✅ *+%dml logged!*\n\n%s %d%%\n💧 %dml / %dml\n\n🎯 %dml to go!",
			logged, bar, result.Percentage, result.TotalToday, result.Goal, result.Remaining)
	}

	// Status only
	status := s.getStatusEmoji(result.Percentage)
	return fmt.Sprintf("💧 *H2Go Status*\n📅 %s\n\n%s %d%%\n\n✅ Logged: *%dml*\n🎯 Goal: *%dml*\n📍 Remaining: *%dml*\n\n%s",
		time.Now().UTC().Format("2006-01-02"), bar, result.Percentage, result.TotalToday, result.Goal, result.Remaining, status)
}

func (s *IntakeService) getStatusEmoji(percentage int) string {
	switch {
	case percentage >= 100:
		return "🎉 Goal achieved!"
	case percentage >= 75:
		return "💪 Almost there!"
	case percentage >= 50:
		return "👍 Halfway there!"
	case percentage >= 25:
		return "💦 Keep going!"
	default:
		return "🚰 Time to hydrate!"
	}
}