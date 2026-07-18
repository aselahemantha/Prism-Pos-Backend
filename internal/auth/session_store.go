package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// SessionStore manages token rotation states in Redis
type SessionStore struct {
	rdb *redis.Client
}

// NewSessionStore creates a new SessionStore instance
func NewSessionStore(rdb *redis.Client) *SessionStore {
	return &SessionStore{rdb: rdb}
}

// CreateSession stores the active refresh token JTI in Redis with a TTL
func (s *SessionStore) CreateSession(ctx context.Context, jti string, userID string, ttl time.Duration) error {
	key := fmt.Sprintf("auth:refresh:%s", jti)
	return s.rdb.Set(ctx, key, userID, ttl).Err()
}

// ValidateSession checks if the refresh token JTI is active and returns the user ID
func (s *SessionStore) ValidateSession(ctx context.Context, jti string) (string, error) {
	key := fmt.Sprintf("auth:refresh:%s", jti)
	userID, err := s.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("session not found or expired")
	}
	return userID, err
}

// InvalidateSession removes the refresh token JTI from Redis
func (s *SessionStore) InvalidateSession(ctx context.Context, jti string) error {
	key := fmt.Sprintf("auth:refresh:%s", jti)
	return s.rdb.Del(ctx, key).Err()
}
