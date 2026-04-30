package handlers

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"

	"github.com/LasithRanahewa/h2go/internal/repository"
)

type UsersHandler struct {
	repo   *repository.DynamoDBRepository
	logger *slog.Logger
}

func NewUsersHandler(repo *repository.DynamoDBRepository, logger *slog.Logger) *UsersHandler {
	return &UsersHandler{repo: repo, logger: logger}
}

type userSummary struct {
	Phone  string `json:"phone"`
	Name   string `json:"name"`
	GoalML int    `json:"goal_ml"`
}

func (h *UsersHandler) HandleListUsers(ctx context.Context, _ events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	users, err := h.repo.ListUsers(ctx)
	if err != nil {
		h.logger.Error("failed to list users", "error", err)
		return h.jsonResponse(500, map[string]string{"error": "failed to list users"})
	}

	summaries := make([]userSummary, 0, len(users))
	for _, u := range users {
		if u.Phone == "" {
			continue
		}
		summaries = append(summaries, userSummary{
			Phone:  u.Phone,
			Name:   u.Name,
			GoalML: u.GoalML,
		})
	}

	return h.jsonResponse(200, map[string]interface{}{
		"users": summaries,
		"count": len(summaries),
	})
}

func (h *UsersHandler) jsonResponse(statusCode int, data interface{}) (events.APIGatewayV2HTTPResponse, error) {
	body, _ := json.Marshal(data)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}
