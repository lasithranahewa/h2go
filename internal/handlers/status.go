package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/LasithRanahewa/h2go/internal/models"
	"github.com/LasithRanahewa/h2go/internal/services"
	"github.com/LasithRanahewa/h2go/internal/utils"
)

type StatusHandler struct {
	intakeService *services.IntakeService
	userService   *services.UserService
	logger        *slog.Logger
}

func NewStatusHandler(intakeService *services.IntakeService, userService *services.UserService, logger *slog.Logger) *StatusHandler {
	return &StatusHandler{
		intakeService: intakeService,
		userService:   userService,
		logger:        logger,
	}
}

func (h *StatusHandler) HandleStatus(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	// Extract phone from path
	path := request.RequestContext.HTTP.Path
	phone := h.extractPhone(path)

	if phone == "" {
		// Try query param
		phone = request.QueryStringParameters["phone"]
	}

	// Clean phone number
	phone = regexp.MustCompile(`\D`).ReplaceAllString(phone, "")

	if phone == "" {
		return h.jsonResponse(400, map[string]string{"error": "Phone number required"})
	}

	h.logger.Info("status request", "phone", phone)

	result, err := h.intakeService.GetProgress(ctx, phone)
	if err != nil {
		h.logger.Error("failed to get progress", "error", err)
		return h.jsonResponse(500, map[string]string{"error": "Database error"})
	}

	bar := utils.BuildProgressBar(result.Percentage)
	message := h.buildStatusMessage(result, bar)

	response := models.StatusResponse{
		UserID:      phone,
		Date:        time.Now().UTC().Format("2006-01-02"),
		TotalML:     result.TotalToday,
		GoalML:      result.Goal,
		RemainingML: result.Remaining,
		Percentage:  result.Percentage,
		Message:     message,
	}

	return h.jsonResponse(200, response)
}

func (h *StatusHandler) extractPhone(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if p == "status" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

func (h *StatusHandler) buildStatusMessage(result *services.IntakeResult, bar string) string {
	switch {
	case result.Percentage >= 100:
		return "🎉 *Great job!*\n\n" + bar + " 100%\n\n✅ " + strconv.Itoa(result.TotalToday) + "ml logged\n🎯 Goal achieved!"
	case result.Percentage >= 75:
		return "💧 *Almost there!*\n\n" + bar + "\n\n✅ Logged\n📍 " + strconv.Itoa(result.Remaining) + "ml to go"
	case result.Percentage >= 50:
		return "💧 *Halfway!*\n\n" + bar + "\n\n📍 " + strconv.Itoa(result.Remaining) + "ml to go\n\nReply 1-4 to log"
	case result.TotalToday > 0:
		return "💧 *Keep going!*\n\n" + bar + "\n\n📍 " + strconv.Itoa(result.Remaining) + "ml to go\n\nReply 1-4 to log"
	default:
		return "💧 *Start your day!*\n\n" + bar + " 0%\n\n🎯 Goal: " + strconv.Itoa(result.Goal) + "ml\n\nReply 1-4 to log"
	}
}

func (h *StatusHandler) jsonResponse(statusCode int, data interface{}) (events.APIGatewayV2HTTPResponse, error) {
	body, _ := json.Marshal(data)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}