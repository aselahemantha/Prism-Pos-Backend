package order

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

// OrderCompletedEvent represents the payload published when an order completes
type OrderCompletedEvent struct {
	OrderID     string    `json:"order_id"`
	StoreID     string    `json:"store_id"`
	TerminalID  string    `json:"terminal_id"`
	TotalAmount float64   `json:"total_amount"`
	Timestamp   time.Time `json:"timestamp"`
}

// OrderEventPublisher publishes events related to order status changes
type OrderEventPublisher interface {
	PublishOrderCompleted(event OrderCompletedEvent) error
}

// mockOrderEventPublisher logs events to the standard console logger
type mockOrderEventPublisher struct{}

func (m *mockOrderEventPublisher) PublishOrderCompleted(event OrderCompletedEvent) error {
	logger.Warn("[ORDER_EVENT] [MOCK_QUEUE] Order completed: Order %s, Store %s, Terminal %s, Total: %f",
		event.OrderID, event.StoreID, event.TerminalID, event.TotalAmount)
	return nil
}

// awsOrderEventPublisher publishes events to AWS SQS queue
type awsOrderEventPublisher struct {
	client   *sqs.Client
	queueURL string
}

func (a *awsOrderEventPublisher) PublishOrderCompleted(event OrderCompletedEvent) error {
	bodyBytes, err := json.Marshal(event)
	if err != nil {
		logger.Error(err, "Failed to marshal SQS order event payload")
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = a.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(a.queueURL),
		MessageBody: aws.String(string(bodyBytes)),
	})
	if err != nil {
		logger.Error(err, "Failed to send order completion event to SQS queue %s", a.queueURL)
		return err
	}

	logger.Info("Successfully published order completed message to SQS queue for order: %s", event.OrderID)
	return nil
}

// NewOrderEventPublisher initializes the order event publisher based on config
func NewOrderEventPublisher(cfg *config.Config) OrderEventPublisher {
	if cfg.SQSOrdersQueueURL == "" {
		logger.Info("SQS_ORDERS_QUEUE_URL is not set. Using Mock Order Event Publisher.")
		return &mockOrderEventPublisher{}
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
		logger.Error(err, "Failed to load AWS config for SQS orders publisher. Falling back to Mock Order Event Publisher.")
		return &mockOrderEventPublisher{}
	}

	sqsClient := sqs.NewFromConfig(awsCfg)
	logger.Info("Successfully initialized AWS SQS order publisher on queue %s", cfg.SQSOrdersQueueURL)

	return &awsOrderEventPublisher{
		client:   sqsClient,
		queueURL: cfg.SQSOrdersQueueURL,
	}
}
