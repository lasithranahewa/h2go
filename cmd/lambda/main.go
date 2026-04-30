package main

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"github.com/LasithRanahewa/h2go/internal/config"
	"github.com/LasithRanahewa/h2go/internal/handlers"
	"github.com/LasithRanahewa/h2go/internal/repository"
	"github.com/LasithRanahewa/h2go/internal/services"
)

var (
	logger         *slog.Logger
	webhookHandler *handlers.WebhookHandler
	statusHandler  *handlers.StatusHandler
	sendHandler    *handlers.SendHandler
	usersHandler   *handlers.UsersHandler
)

func init() {
	// Initialize logger
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Load configuration
	config.Load()

	// Initialize repository
	repo, err := repository.NewDynamoDBRepository()
	if err != nil {
		logger.Error("failed to initialize repository", "error", err)
		os.Exit(1)
	}

	// Initialize services
	whatsappService := services.NewWhatsAppService(logger)
	userService := services.NewUserService(repo, logger)
	intakeService := services.NewIntakeService(repo, userService, logger)

	// Initialize handlers
	webhookHandler = handlers.NewWebhookHandler(whatsappService, intakeService, userService, logger)
	statusHandler = handlers.NewStatusHandler(intakeService, userService, logger)
	sendHandler = handlers.NewSendHandler(whatsappService, logger)
	usersHandler = handlers.NewUsersHandler(repo, logger)

	logger.Info("Lambda initialized successfully")
}

func handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	path := request.RequestContext.HTTP.Path
	method := request.RequestContext.HTTP.Method

	logger.Info("request received", "method", method, "path", path)

	// Route requests
	switch {
	// GET /webhook - Meta verification
	case method == "GET" && strings.Contains(path, "webhook"):
		return webhookHandler.HandleVerification(request)

	// POST /webhook - Incoming messages
	case method == "POST" && strings.Contains(path, "webhook"):
		return webhookHandler.HandleMessage(ctx, request)

	// GET /status/{phone} - Progress API for n8n
	case method == "GET" && strings.Contains(path, "status"):
		return statusHandler.HandleStatus(ctx, request)

	// POST /send - Send message API for n8n
	case method == "POST" && strings.Contains(path, "send"):
		return sendHandler.HandleSend(ctx, request)

	// GET /users - List all users for n8n
	case method == "GET" && strings.Contains(path, "users"):
		return usersHandler.HandleListUsers(ctx, request)

	default:
		logger.Warn("route not found", "method", method, "path", path)
		return events.APIGatewayV2HTTPResponse{
			StatusCode: 404,
			Body:       `{"error":"Not found"}`,
			Headers:    map[string]string{"Content-Type": "application/json"},
		}, nil
	}
}

func main() {
	lambda.Start(handler)
}