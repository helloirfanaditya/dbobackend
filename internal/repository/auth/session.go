package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// ErrSessionNotFound is returned when a session key is missing or expired.
var ErrSessionNotFound = errors.New("auth session not found")

type SessionRepository interface {
	Create(ctx context.Context, sessionID, userID uuid.UUID, kind string, ttl time.Duration) error
	FindUserID(ctx context.Context, sessionID uuid.UUID, kind string) (uuid.UUID, error)
	Delete(ctx context.Context, sessionID uuid.UUID, kind string) error
}

type redisSessionRepository struct {
	client *redis.Client
}

func NewRedisSessionRepository(client *redis.Client) SessionRepository {
	return &redisSessionRepository{client: client}
}

func (r *redisSessionRepository) Create(ctx context.Context, sessionID, userID uuid.UUID, kind string, ttl time.Duration) error {
	return r.client.Set(ctx, sessionKey(kind, sessionID), userID.String(), ttl).Err()
}

func (r *redisSessionRepository) FindUserID(ctx context.Context, sessionID uuid.UUID, kind string) (uuid.UUID, error) {
	value, err := r.client.Get(ctx, sessionKey(kind, sessionID)).Result()
	if errors.Is(err, redis.Nil) {
		return uuid.Nil, ErrSessionNotFound
	}
	if err != nil {
		return uuid.Nil, err
	}

	userID, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid auth session user id: %w", err)
	}
	return userID, nil
}

func (r *redisSessionRepository) Delete(ctx context.Context, sessionID uuid.UUID, kind string) error {
	return r.client.Del(ctx, sessionKey(kind, sessionID)).Err()
}

func sessionKey(kind string, sessionID uuid.UUID) string {
	return "auth:" + kind + ":" + sessionID.String()
}
