package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	appConfig "github.com/LasithRanahewa/h2go/internal/config"
	"github.com/LasithRanahewa/h2go/internal/models"
)

type DynamoDBRepository struct {
	client    *dynamodb.Client
	tableName string
}

var repo *DynamoDBRepository

func NewDynamoDBRepository() (*DynamoDBRepository, error) {
	if repo != nil {
		return repo, nil
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	appCfg := appConfig.Get()

	repo = &DynamoDBRepository{
		client:    dynamodb.NewFromConfig(cfg),
		tableName: appCfg.TableName,
	}

	return repo, nil
}

// ==================== User Profile ====================

func (r *DynamoDBRepository) GetUserProfile(ctx context.Context, userID string) (*models.UserProfile, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "USER#" + userID},
			"SK": &types.AttributeValueMemberS{Value: "PROFILE"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	if result.Item == nil {
		// Return default profile
		return &models.UserProfile{
			GoalML: appConfig.Get().DefaultGoalML,
		}, nil
	}

	var profile models.UserProfile
	if err := attributevalue.UnmarshalMap(result.Item, &profile); err != nil {
		return nil, fmt.Errorf("failed to unmarshal profile: %w", err)
	}

	if profile.GoalML == 0 {
		profile.GoalML = appConfig.Get().DefaultGoalML
	}

	return &profile, nil
}

func (r *DynamoDBRepository) SaveUserProfile(ctx context.Context, profile *models.UserProfile) error {
	profile.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if profile.CreatedAt == "" {
		profile.CreatedAt = profile.UpdatedAt
	}
	if profile.GoalML == 0 {
		profile.GoalML = appConfig.Get().DefaultGoalML
	}

	av, err := attributevalue.MarshalMap(profile)
	if err != nil {
		return fmt.Errorf("failed to marshal profile: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to save profile: %w", err)
	}

	return nil
}

// ==================== Intake Records ====================

func (r *DynamoDBRepository) SaveIntake(ctx context.Context, record *models.IntakeRecord) error {
	av, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal intake: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to save intake: %w", err)
	}

	return nil
}

func (r *DynamoDBRepository) GetDailyIntake(ctx context.Context, userID, date string) ([]models.IntakeRecord, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "USER#" + userID},
			":sk": &types.AttributeValueMemberS{Value: "INTAKE#" + date},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query intake: %w", err)
	}

	var records []models.IntakeRecord
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &records); err != nil {
		return nil, fmt.Errorf("failed to unmarshal intake: %w", err)
	}

	return records, nil
}

func (r *DynamoDBRepository) ListUsers(ctx context.Context) ([]models.UserProfile, error) {
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("SK = :sk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":sk": &types.AttributeValueMemberS{Value: "PROFILE"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to scan users: %w", err)
	}

	var users []models.UserProfile
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &users); err != nil {
		return nil, fmt.Errorf("failed to unmarshal users: %w", err)
	}

	return users, nil
}

func (r *DynamoDBRepository) GetDailyTotal(ctx context.Context, userID, date string) (int, error) {
	records, err := r.GetDailyIntake(ctx, userID, date)
	if err != nil {
		return 0, err
	}

	total := 0
	for _, r := range records {
		total += r.AmountML
	}

	return total, nil
}