package config

import (
	"os"
)

type Config struct {
	// DynamoDB
	TableName string

	// WhatsApp API
	WhatsAppAccessToken   string
	WhatsAppPhoneNumberID string
	WhatsAppVerifyToken   string

	// App Settings
	DefaultGoalML int
	MaxGoalML     int
	MinGoalML     int
}

var cfg *Config

func Load() *Config {
	if cfg != nil {
		return cfg
	}

	cfg = &Config{
		// DynamoDB
		TableName: getEnv("DYNAMODB_TABLE", "h2go-intake"),

		// WhatsApp API
		WhatsAppAccessToken:   getEnv("WHATSAPP_ACCESS_TOKEN", ""),
		WhatsAppPhoneNumberID: getEnv("WHATSAPP_PHONE_NUMBER_ID", ""),
		WhatsAppVerifyToken:   getEnv("WHATSAPP_VERIFY_TOKEN", "h2go_verify_token"),

		// App Settings
		DefaultGoalML: 2000,
		MaxGoalML:     10000,
		MinGoalML:     500,
	}

	return cfg
}

func Get() *Config {
	if cfg == nil {
		return Load()
	}
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}