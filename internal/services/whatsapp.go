package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/LasithRanahewa/h2go/internal/config"
	"github.com/LasithRanahewa/h2go/internal/models"
)

type WhatsAppService struct {
	client      *http.Client
	accessToken string
	phoneID     string
	logger      *slog.Logger
}

var waService *WhatsAppService

func NewWhatsAppService(logger *slog.Logger) *WhatsAppService {
	if waService != nil {
		return waService
	}

	cfg := config.Get()

	waService = &WhatsAppService{
		client:      &http.Client{Timeout: 30 * time.Second},
		accessToken: cfg.WhatsAppAccessToken,
		phoneID:     cfg.WhatsAppPhoneNumberID,
		logger:      logger,
	}

	logger.Info("WhatsApp service initialized",
		"phoneID", cfg.WhatsAppPhoneNumberID,
		"hasToken", cfg.WhatsAppAccessToken != "",
	)

	return waService
}

func (s *WhatsAppService) SendTextMessage(ctx context.Context, to, message string) error {
	if s.accessToken == "" || s.phoneID == "" {
		s.logger.Error("WhatsApp not configured",
			"hasToken", s.accessToken != "",
			"hasPhoneID", s.phoneID != "",
		)
		return fmt.Errorf("WhatsApp not configured")
	}

	url := fmt.Sprintf("https://graph.facebook.com/v18.0/%s/messages", s.phoneID)

	payload := models.SendMessageRequest{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "text",
		Text: &models.SendText{
			PreviewURL: false,
			Body:       message,
		},
	}

	s.logger.Info("sending WhatsApp message", "to", to, "url", url)

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		s.logger.Error("HTTP request failed", "error", err)
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	s.logger.Info("WhatsApp API response",
		"status", resp.StatusCode,
		"body", string(body),
	)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func (s *WhatsAppService) SendButtonMessage(ctx context.Context, to, message string, buttons []models.InteractiveButton) error {
	if s.accessToken == "" || s.phoneID == "" {
		return fmt.Errorf("WhatsApp not configured")
	}

	url := fmt.Sprintf("https://graph.facebook.com/v18.0/%s/messages", s.phoneID)

	payload := models.SendMessageRequest{
		MessagingProduct: "whatsapp",
		RecipientType:    "individual",
		To:               to,
		Type:             "interactive",
		Interactive: &models.SendInteractive{
			Type: "button",
			Body: &models.InteractiveBody{Text: message},
			Action: &models.InteractiveAction{
				Buttons: buttons,
			},
		},
	}

	jsonData, _ := json.Marshal(payload)

	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Authorization", "Bearer "+s.accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s", string(body))
	}

	return nil
}