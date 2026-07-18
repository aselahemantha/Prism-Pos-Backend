package cache

import (
	"context"
	"fmt"
	"time"

	"prism-pos/internal/platform/config"
	"prism-pos/internal/platform/logger"

	"github.com/redis/go-redis/v9"
)

// ConnectRedis establishes connection to Redis cache using configuration
func ConnectRedis(cfg *config.Config) (*redis.Client, error) {
	addr := fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	// Setup context with timeout to ping Redis
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	logger.Info("Successfully connected to Redis at %s", addr)

	return rdb, nil
}
