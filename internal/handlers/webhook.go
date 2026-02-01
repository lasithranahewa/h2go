package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	"github.com/LasithRanahewa/h2go/internal/config"
	"github.com/LasithRanahewa/h2go/internal/models"
	"github.com/LasithRanahewa/h2go/internal/services"
	"github.com/LasithRanahewa/h2go/internal/utils"
)

type WebhookHandler struct {
	whatsapp      *services.WhatsAppService
	intakeService *services.IntakeService
	userService   *services.UserService
	logger        *slog.Logger
}

func NewWebhookHandler(
	whatsapp *services.WhatsAppService,
	intakeService *services.IntakeService,
	userService *services.UserService,
	logger *slog.Logger,
) *WebhookHandler {
	return &WebhookHandler{
		whatsapp:      whatsapp,
		intakeService: intakeService,
		userService:   userService,
		logger:        logger,
	}
}

// HandleVerification handles Meta webhook verification
func (h *WebhookHandler) HandleVerification(request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	mode := request.QueryStringParameters["hub.mode"]
	token := request.QueryStringParameters["hub.verify_token"]
	challenge := request.QueryStringParameters["hub.challenge"]

	h.logger.Info("webhook verification",
		"mode", mode,
		"tokenReceived", token,
	)

	expectedToken := config.Get().WhatsAppVerifyToken

	if mode == "subscribe" && token == expectedToken {
		h.logger.Info("webhook verified successfully")
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 200,
			Body:       challenge,
			Headers:    map[string]string{"Content-Type": "text/plain"},
		}, nil
	}

	h.logger.Error("webhook verification failed",
		"expected", expectedToken,
		"received", token,
	)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: 403,
		Body:       "Forbidden",
	}, nil
}

// HandleMessage handles incoming WhatsApp messages
func (h *WebhookHandler) HandleMessage(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	h.logger.Info("webhook received", "bodyLength", len(request.Body))

	var payload models.WebhookPayload
	if err := json.Unmarshal([]byte(request.Body), &payload); err != nil {
		h.logger.Error("failed to parse webhook", "error", err)
		return jsonResponse(200, map[string]string{"status": "ok"})
	}

	// Process messages SYNCHRONOUSLY (NOT in goroutine!)
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			if change.Field != "messages" {
				continue
			}

			// Skip status updates
			if len(change.Value.Statuses) > 0 {
				h.logger.Info("status update received, skipping")
				continue
			}

			for _, msg := range change.Value.Messages {
				h.processMessageSync(ctx, change.Value, msg)
			}
		}
	}

	return jsonResponse(200, map[string]string{"status": "ok"})
}

// processMessageSync processes a message synchronously (FIXED - no goroutine)
func (h *WebhookHandler) processMessageSync(ctx context.Context, value models.Value, msg models.Message) {
	userPhone := msg.From

	// Get user name from contacts
	var userName string
	for _, contact := range value.Contacts {
		if contact.WaID == userPhone {
			userName = contact.Profile.Name
			break
		}
	}
	if userName == "" {
		userName = "there"
	}

	h.logger.Info("processing message",
		"from", userPhone,
		"name", userName,
		"type", msg.Type,
	)

	// Extract message text
	text := h.extractMessageText(msg)
	if text == "" {
		h.logger.Info("no text content, sending help")
		h.sendReply(ctx, userPhone, "Please send a text message. Type *help* for commands.")
		return
	}

	h.logger.Info("message text", "text", text)

	// Update user name in background (this is ok as goroutine since it's not critical)
	go h.userService.UpdateName(context.Background(), userPhone, userName)

	// Process command and get response
	response := h.processCommand(ctx, userPhone, userName, text)

	h.logger.Info("sending reply", "to", userPhone, "responsePreview", truncateString(response, 50))

	// Send reply SYNCHRONOUSLY (NOT in goroutine!)
	h.sendReply(ctx, userPhone, response)
}

func (h *WebhookHandler) extractMessageText(msg models.Message) string {
	switch msg.Type {
	case "text":
		if msg.Text != nil {
			return msg.Text.Body
		}
	case "button":
		if msg.Button != nil {
			return msg.Button.Payload
		}
	case "interactive":
		if msg.Interactive != nil {
			if msg.Interactive.ButtonReply != nil {
				return msg.Interactive.ButtonReply.ID
			}
			if msg.Interactive.ListReply != nil {
				return msg.Interactive.ListReply.ID
			}
		}
	}
	return ""
}

func (h *WebhookHandler) sendReply(ctx context.Context, to, message string) {
	if err := h.whatsapp.SendTextMessage(ctx, to, message); err != nil {
		h.logger.Error("failed to send reply", "to", to, "error", err)
	} else {
		h.logger.Info("reply sent successfully", "to", to)
	}
}

func (h *WebhookHandler) processCommand(ctx context.Context, userID, userName, text string) string {
	text = strings.ToLower(strings.TrimSpace(text))
	cfg := config.Get()

	switch {
	// Goal commands
	case strings.HasPrefix(text, "goal "):
		goalStr := strings.TrimPrefix(text, "goal ")
		goalML, err := utils.ParseMilliliters(goalStr)
		if err != nil || goalML <= 0 {
			return fmt.Sprintf("❌ Invalid goal: '%s'\n\nExamples:\n• *goal 2500*\n• *goal 3l*", goalStr)
		}
		if goalML < cfg.MinGoalML || goalML > cfg.MaxGoalML {
			return fmt.Sprintf("❌ Goal must be between %dml and %dml", cfg.MinGoalML, cfg.MaxGoalML)
		}

		oldGoal := h.userService.GetGoal(ctx, userID)
		if err := h.userService.SetGoal(ctx, userID, userName, goalML); err != nil {
			return "❌ Failed to update goal"
		}

		result, _ := h.intakeService.GetProgress(ctx, userID)
		bar := utils.BuildProgressBar(result.Percentage)

		return fmt.Sprintf("✅ *Goal Updated!*\n\n🎯 New: *%dml*\n📊 Previous: %dml\n\n*Today:*\n%s %d%%\n💧 %dml / %dml",
			goalML, oldGoal, bar, result.Percentage, result.TotalToday, goalML)

	case text == "goal":
		goal := h.userService.GetGoal(ctx, userID)
		result, _ := h.intakeService.GetProgress(ctx, userID)
		return fmt.Sprintf("🎯 *Your Goal: %dml*\n📊 Today: %dml (%d%%)\n\n*Change:*\n• *goal 2500*\n• *goal 3l*\n• *reset*",
			goal, result.TotalToday, result.Percentage)

	case text == "reset":
		oldGoal := h.userService.GetGoal(ctx, userID)
		h.userService.ResetGoal(ctx, userID)
		return fmt.Sprintf("✅ *Goal Reset!*\n\n🎯 Goal: *%dml*\n📊 Previous: %dml", cfg.DefaultGoalML, oldGoal)

	case text == "settings" || text == "profile":
		profile, _ := h.userService.GetProfile(ctx, userID)
		result, _ := h.intakeService.GetProgress(ctx, userID)
		name := profile.Name
		if name == "" {
			name = userName
		}
		goal := profile.GoalML
		if goal == 0 {
			goal = cfg.DefaultGoalML
		}
		return fmt.Sprintf("⚙️ *H2Go Settings*\n\n👤 %s\n📱 %s\n🎯 Goal: %dml\n📊 Today: %dml (%d%%)\n\n*Commands:*\n• *goal 2500*\n• *reset*",
			name, userID, goal, result.TotalToday, result.Percentage)

	// Intake commands
	case strings.HasPrefix(text, "log "):
		return h.handleLog(ctx, userID, strings.TrimPrefix(text, "log "))

	case strings.HasPrefix(text, "add "):
		return h.handleLog(ctx, userID, strings.TrimPrefix(text, "add "))

	// Quick log
	case text == "1" || text == "log_250":
		return h.logAmount(ctx, userID, 250)
	case text == "2" || text == "log_500":
		return h.logAmount(ctx, userID, 500)
	case text == "3" || text == "log_750":
		return h.logAmount(ctx, userID, 750)
	case text == "4" || text == "log_1000":
		return h.logAmount(ctx, userID, 1000)

	// Status
	case text == "status" || text == "today" || text == "s":
		result, err := h.intakeService.GetProgress(ctx, userID)
		if err != nil {
			return "❌ Could not fetch status"
		}
		return h.intakeService.BuildProgressMessage(result, 0)

	// Help
	case text == "help" || text == "hi" || text == "hello" || text == "start" || text == "":
		return h.helpMessage(ctx, userID, userName)

	case text == "menu" || text == "m":
		return h.quickMenu()

	default:
		// Try to parse as number
		if ml, err := utils.ParseMilliliters(text); err == nil && ml > 0 {
			return h.logAmount(ctx, userID, ml)
		}
		return h.helpMessage(ctx, userID, userName)
	}
}

func (h *WebhookHandler) handleLog(ctx context.Context, userID, amountStr string) string {
	ml, err := utils.ParseMilliliters(amountStr)
	if err != nil || ml <= 0 {
		return fmt.Sprintf("❌ Invalid: '%s'\n\nTry: *500* or *500ml*", amountStr)
	}
	return h.logAmount(ctx, userID, ml)
}

func (h *WebhookHandler) logAmount(ctx context.Context, userID string, ml int) string {
	result, err := h.intakeService.LogIntake(ctx, userID, ml)
	if err != nil {
		h.logger.Error("failed to log intake", "error", err)
		return "❌ Failed to log. Please try again."
	}
	return h.intakeService.BuildProgressMessage(result, ml)
}

func (h *WebhookHandler) helpMessage(ctx context.Context, userID, name string) string {
	goal := h.userService.GetGoal(ctx, userID)
	return fmt.Sprintf(`👋 *Hey %s!*

💧 *H2Go* - Water Tracker

*Quick Log:*
• *1* = 250ml  • *3* = 750ml
• *2* = 500ml  • *4* = 1000ml

*Commands:*
• *500* - Log 500ml
• *status* - Today's progress
• *goal 2500* - Set daily goal
• *settings* - View settings

🎯 Your goal: %dml/day`, name, goal)
}

func (h *WebhookHandler) quickMenu() string {
	return `💧 *Quick Log*

*1* - 🥤 250ml
*2* - 🧃 500ml
*3* - 💧 750ml
*4* - 🧊 1000ml

Or type: *350*

*Settings:*
• *goal 2500*
• *status*`
}

func truncateString(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func jsonResponse(statusCode int, data interface{}) (events.APIGatewayV2HTTPResponse, error) {
	body, _ := json.Marshal(data)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}