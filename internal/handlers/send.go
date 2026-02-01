package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"regexp"

	"github.com/aws/aws-lambda-go/events"

	"github.com/LasithRanahewa/h2go/internal/models"
	"github.com/LasithRanahewa/h2go/internal/services"
)

type SendHandler struct {
	whatsapp *services.WhatsAppService
	logger   *slog.Logger
}

func NewSendHandler(whatsapp *services.WhatsAppService, logger *slog.Logger) *SendHandler {
	return &SendHandler{
		whatsapp: whatsapp,
		logger:   logger,
	}
}

func (h *SendHandler) HandleSend(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var body models.SendRequest
	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return h.jsonResponse(400, map[string]string{"error": "Invalid JSON"})
	}

	if body.Phone == "" || body.Message == "" {
		return h.jsonResponse(400, map[string]string{"error": "phone and message required"})
	}

	// Clean phone number
	phone := regexp.MustCompile(`\D`).ReplaceAllString(body.Phone, "")

	h.logger.Info("send request", "phone", phone)

	if err := h.whatsapp.SendTextMessage(ctx, phone, body.Message); err != nil {
		h.logger.Error("failed to send message", "error", err)
		return h.jsonResponse(500, map[string]string{"error": err.Error()})
	}

	return h.jsonResponse(200, map[string]string{"status": "sent", "to": phone})
}

func (h *SendHandler) jsonResponse(statusCode int, data interface{}) (events.APIGatewayV2HTTPResponse, error) {
	body, _ := json.Marshal(data)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}