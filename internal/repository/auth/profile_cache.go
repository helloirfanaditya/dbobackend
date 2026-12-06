package auth

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	authDTO "dbobackend/internal/dto/auth"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type ProfileCache interface {
	// Get returns (nil, nil) on a cache miss.
	Get(ctx context.Context, userID uuid.UUID) (*authDTO.ProfileResponse, error)
	Set(ctx context.Context, userID uuid.UUID, profile *authDTO.ProfileResponse, ttl time.Duration) error
	Delete(ctx context.Context, userID uuid.UUID) error
}

type redisProfileCache struct {
	client *redis.Client
}

func NewRedisProfileCache(client *redis.Client) ProfileCache {
	return &redisProfileCache{client: client}
}

func (c *redisProfileCache) Get(ctx context.Context, userID uuid.UUID) (*authDTO.ProfileResponse, error) {
	raw, err := c.client.Get(ctx, profileKey(userID)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var profile authDTO.ProfileResponse
	if err := json.Unmarshal(raw, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

func (c *redisProfileCache) Set(ctx context.Context, userID uuid.UUID, profile *authDTO.ProfileResponse, ttl time.Duration) error {
	payload, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, profileKey(userID), payload, ttl).Err()
}

func (c *redisProfileCache) Delete(ctx context.Context, userID uuid.UUID) error {
	return c.client.Del(ctx, profileKey(userID)).Err()
}

func profileKey(userID uuid.UUID) string {
	return "auth:profile:" + userID.String()
}
