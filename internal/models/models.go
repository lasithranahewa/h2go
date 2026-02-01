package models

import "time"

// ==================== Database Models ====================

type UserProfile struct {
	PK        string `dynamodbav:"PK"`
	SK        string `dynamodbav:"SK"`
	GoalML    int    `dynamodbav:"goal_ml"`
	Name      string `dynamodbav:"name"`
	Phone     string `dynamodbav:"phone"`
	CreatedAt string `dynamodbav:"created_at"`
	UpdatedAt string `dynamodbav:"updated_at"`
}

type IntakeRecord struct {
	PK        string `dynamodbav:"PK"`
	SK        string `dynamodbav:"SK"`
	GSI1PK    string `dynamodbav:"GSI1PK"`
	GSI1SK    string `dynamodbav:"GSI1SK"`
	AmountML  int    `dynamodbav:"amount_ml"`
	Source    string `dynamodbav:"source"`
	CreatedAt string `dynamodbav:"created_at"`
	TTL       int64  `dynamodbav:"ttl"`
}

// ==================== WhatsApp Webhook Models ====================

type WebhookPayload struct {
	Object string  `json:"object"`
	Entry  []Entry `json:"entry"`
}

type Entry struct {
	ID      string   `json:"id"`
	Changes []Change `json:"changes"`
}

type Change struct {
	Value Value  `json:"value"`
	Field string `json:"field"`
}

type Value struct {
	MessagingProduct string    `json:"messaging_product"`
	Metadata         Metadata  `json:"metadata"`
	Contacts         []Contact `json:"contacts,omitempty"`
	Messages         []Message `json:"messages,omitempty"`
	Statuses         []Status  `json:"statuses,omitempty"`
}

type Metadata struct {
	DisplayPhoneNumber string `json:"display_phone_number"`
	PhoneNumberID      string `json:"phone_number_id"`
}

type Contact struct {
	Profile Profile `json:"profile"`
	WaID    string  `json:"wa_id"`
}

type Profile struct {
	Name string `json:"name"`
}

type Message struct {
	From        string       `json:"from"`
	ID          string       `json:"id"`
	Timestamp   string       `json:"timestamp"`
	Type        string       `json:"type"`
	Text        *TextContent `json:"text,omitempty"`
	Button      *Button      `json:"button,omitempty"`
	Interactive *Interactive `json:"interactive,omitempty"`
}

type TextContent struct {
	Body string `json:"body"`
}

type Button struct {
	Text    string `json:"text"`
	Payload string `json:"payload"`
}

type Interactive struct {
	Type        string       `json:"type"`
	ButtonReply *ButtonReply `json:"button_reply,omitempty"`
	ListReply   *ListReply   `json:"list_reply,omitempty"`
}

type ButtonReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type ListReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Status struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

// ==================== WhatsApp Send Models ====================

type SendMessageRequest struct {
	MessagingProduct string           `json:"messaging_product"`
	RecipientType    string           `json:"recipient_type"`
	To               string           `json:"to"`
	Type             string           `json:"type"`
	Text             *SendText        `json:"text,omitempty"`
	Interactive      *SendInteractive `json:"interactive,omitempty"`
}

type SendText struct {
	PreviewURL bool   `json:"preview_url"`
	Body       string `json:"body"`
}

type SendInteractive struct {
	Type   string             `json:"type"`
	Body   *InteractiveBody   `json:"body"`
	Action *InteractiveAction `json:"action"`
}

type InteractiveBody struct {
	Text string `json:"text"`
}

type InteractiveAction struct {
	Buttons []InteractiveButton `json:"buttons,omitempty"`
}

type InteractiveButton struct {
	Type  string            `json:"type"`
	Reply *InteractiveReply `json:"reply"`
}

type InteractiveReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// ==================== API Response Models ====================

type StatusResponse struct {
	UserID      string `json:"user_id"`
	Date        string `json:"date"`
	TotalML     int    `json:"total_ml"`
	GoalML      int    `json:"goal_ml"`
	RemainingML int    `json:"remaining_ml"`
	Percentage  int    `json:"percentage"`
	Message     string `json:"message"`
}

type SendRequest struct {
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

// ==================== Helper Functions ====================

func NewIntakeRecord(userID string, amountML int, source string) *IntakeRecord {
	now := time.Now().UTC()
	today := now.Format("2006-01-02")

	return &IntakeRecord{
		PK:        "USER#" + userID,
		SK:        "INTAKE#" + now.Format(time.RFC3339),
		GSI1PK:    "DATE#" + today,
		GSI1SK:    "USER#" + userID + "#" + now.Format("150405"),
		AmountML:  amountML,
		Source:    source,
		CreatedAt: now.Format(time.RFC3339),
		TTL:       now.AddDate(0, 0, 90).Unix(),
	}
}

func NewUserProfile(userID, name string, goalML int) *UserProfile {
	now := time.Now().UTC().Format(time.RFC3339)

	return &UserProfile{
		PK:        "USER#" + userID,
		SK:        "PROFILE",
		GoalML:    goalML,
		Name:      name,
		Phone:     userID,
		CreatedAt: now,
		UpdatedAt: now,
	}
}