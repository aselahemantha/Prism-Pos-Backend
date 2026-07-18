package order

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"prism-pos/internal/platform/config"
	"prism-pos/internal/platform/logger"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ReceiptUploader uploads receipt PDF files to a storage medium
type ReceiptUploader interface {
	UploadReceipt(orderID string, pdfBytes []byte) (string, error)
}

// localReceiptUploader saves PDF files to local disk storage
type localReceiptUploader struct {
	baseDir string
}

func (l *localReceiptUploader) UploadReceipt(orderID string, pdfBytes []byte) (string, error) {
	if err := os.MkdirAll(l.baseDir, 0755); err != nil {
		logger.Error(err, "Failed to create local receipts storage directory")
		return "", err
	}

	filename := fmt.Sprintf("%s.pdf", orderID)
	filePath := filepath.Join(l.baseDir, filename)

	if err := os.WriteFile(filePath, pdfBytes, 0644); err != nil {
		logger.Error(err, "Failed to write local receipt PDF file")
		return "", err
	}

	// Returns the path that can be served via static file router
	servingURL := fmt.Sprintf("/receipts/%s", filename)
	logger.Info("[RECEIPT_UPLOADER] [LOCAL] Saved receipt locally to %s, serving at %s", filePath, servingURL)
	return servingURL, nil
}

// awsReceiptUploader uploads PDF files to AWS S3 bucket
type awsReceiptUploader struct {
	client *s3.Client
	bucket string
	region string
}

func (a *awsReceiptUploader) UploadReceipt(orderID string, pdfBytes []byte) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	key := fmt.Sprintf("receipts/%s.pdf", orderID)

	_, err := a.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(a.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(pdfBytes),
		ContentType: aws.String("application/pdf"),
	})

	if err != nil {
		logger.Error(err, "Failed to upload receipt to S3 bucket %s with key %s", a.bucket, key)
		return "", err
	}

	s3URL := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", a.bucket, a.region, key)
	logger.Info("[RECEIPT_UPLOADER] [S3] Successfully uploaded receipt for order %s to S3: %s", orderID, s3URL)
	return s3URL, nil
}

// NewReceiptUploader initializes storage uploader according to config
func NewReceiptUploader(cfg *config.Config) ReceiptUploader {
	if cfg.S3ReceiptsBucket == "" {
		logger.Info("S3_RECEIPTS_BUCKET is not set. Using Local Receipt Uploader (saving to storage/receipts/).")
		return &localReceiptUploader{baseDir: "./storage/receipts"}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var opts []func(*awsconfig.LoadOptions) error
	region := cfg.AWSRegion
	if region == "" {
		region = "us-east-1" // default fallback
	}
	opts = append(opts, awsconfig.WithRegion(region))

	if cfg.AWSAccessKeyID != "" && cfg.AWSSecretAccessKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		logger.Error(err, "Failed to load AWS config for S3. Falling back to Local Receipt Uploader.")
		return &localReceiptUploader{baseDir: "./storage/receipts"}
	}

	s3Client := s3.NewFromConfig(awsCfg)
	logger.Info("Successfully initialized AWS S3 receipt uploader on bucket: %s", cfg.S3ReceiptsBucket)

	return &awsReceiptUploader{
		client: s3Client,
		bucket: cfg.S3ReceiptsBucket,
		region: region,
	}
}
