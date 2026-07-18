package inventory

import (
	"context"
	"encoding/json"
	"time"

	"prism-pos/internal/platform/config"
	"prism-pos/internal/platform/logger"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

// StockAlertPayload defines the SQS message payload structure for stock alerts
type StockAlertPayload struct {
	StoreID      string    `json:"store_id"`
	ProductID    string    `json:"product_id"`
	ProductName  string    `json:"product_name"`
	SKU          string    `json:"sku"`
	Quantity     float64   `json:"quantity"`
	ReorderLevel float64   `json:"reorder_level"`
	Timestamp    time.Time `json:"timestamp"`
}

// QueuePublisher interface provides abstraction for publishing queue messages
type QueuePublisher interface {
	PublishAlert(payload StockAlertPayload) error
}

// mockQueuePublisher logs alerts locally rather than publishing to AWS
type mockQueuePublisher struct{}

func (m *mockQueuePublisher) PublishAlert(payload StockAlertPayload) error {
	logger.Warn("[STOCK_ALERT] [MOCK_QUEUE] Low stock alert: Product %s (SKU: %s) in store %s has quantity %f, which is below reorder level %f",
		payload.ProductName, payload.SKU, payload.StoreID, payload.Quantity, payload.ReorderLevel)
	return nil
}

// awsQueuePublisher publishes messages to a real AWS SQS queue
type awsQueuePublisher struct {
	client   *sqs.Client
	queueURL string
}

func (a *awsQueuePublisher) PublishAlert(payload StockAlertPayload) error {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		logger.Error(err, "Failed to marshal SQS alert payload")
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = a.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(a.queueURL),
		MessageBody: aws.String(string(bodyBytes)),
	})
	if err != nil {
		logger.Error(err, "Failed to send stock alert message to SQS queue %s", a.queueURL)
		return err
	}

	logger.Info("Successfully published stock alert message to SQS queue for product: %s", payload.SKU)
	return nil
}

// NewQueuePublisher initializes the publisher based on config parameters
func NewQueuePublisher(cfg *config.Config) QueuePublisher {
	if cfg.SQSAlertsQueueURL == "" {
		logger.Info("SQS_ALERTS_QUEUE_URL is not set. Using Mock Queue Publisher.")
		return &mockQueuePublisher{}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var opts []func(*awsconfig.LoadOptions) error
	if cfg.AWSRegion != "" {
		opts = append(opts, awsconfig.WithRegion(cfg.AWSRegion))
	}
	if cfg.AWSAccessKeyID != "" && cfg.AWSSecretAccessKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		logger.Error(err, "Failed to load AWS config for SQS. Falling back to Mock Queue Publisher.")
		return &mockQueuePublisher{}
	}

	sqsClient := sqs.NewFromConfig(awsCfg)
	logger.Info("Successfully initialized AWS SQS queue publisher on %s", cfg.SQSAlertsQueueURL)

	return &awsQueuePublisher{
		client:   sqsClient,
		queueURL: cfg.SQSAlertsQueueURL,
	}
}
