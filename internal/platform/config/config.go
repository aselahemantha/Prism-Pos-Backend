package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort string `mapstructure:"APP_PORT"`
	AppEnv  string `mapstructure:"APP_ENV"`
	GinMode string `mapstructure:"GIN_MODE"`

	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBSslMode  string `mapstructure:"DB_SSLMODE"`

	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     string `mapstructure:"REDIS_PORT"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	JWTSecret           string `mapstructure:"JWT_SECRET"`
	JWTAccessTTLMinutes int    `mapstructure:"JWT_ACCESS_TTL_MINUTES"`
	JWTRefreshTTLDays   int    `mapstructure:"JWT_REFRESH_TTL_DAYS"`

	AWSRegion          string `mapstructure:"AWS_REGION"`
	AWSAccessKeyID     string `mapstructure:"AWS_ACCESS_KEY_ID"`
	AWSSecretAccessKey string `mapstructure:"AWS_SECRET_ACCESS_KEY"`
	SQSAlertsQueueURL  string `mapstructure:"SQS_ALERTS_QUEUE_URL"`
	S3ReceiptsBucket   string `mapstructure:"S3_RECEIPTS_BUCKET"`
	SQSOrdersQueueURL  string `mapstructure:"SQS_ORDERS_QUEUE_URL"`
}

func Load() (*Config, error) {
	viper.AddConfigPath(".")
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	// Set automatic environment variables reading
	viper.AutomaticEnv()
	// Replace dot with underscore in env keys
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// If .env file exists, read it
	_ = viper.ReadInConfig()

	// Bind to struct
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	// Set defaults if not provided
	if config.AppPort == "" {
		config.AppPort = "8080"
	}
	if config.AppEnv == "" {
		config.AppEnv = "development"
	}
	if config.GinMode == "" {
		config.GinMode = "debug"
	}

	return &config, nil
}
