package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const stateKey = "gcpmessages"

type ServiceState struct {
	ID string `json:"id"`
}

type RedisConnection struct {
	client *redis.Client
}

func NewRedisClient(ctx context.Context, config *ServiceConfig) (*RedisConnection, error) {
	ctx, cancel := context.WithDeadline(ctx, time.Now().Add(5*time.Second))
	defer cancel()

	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", config.Redis.Host, config.Redis.Port),
		DB:   0,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisConnection{client: client}, nil
}

func (r *RedisConnection) Close() error {
	return r.client.Close()
}

func (r *RedisConnection) LoadState(ctx context.Context, state *ServiceState) error {
	if state == nil {
		return errors.New("state cannot be nil")
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	data, err := r.client.Get(timeoutCtx, stateKey).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return fmt.Errorf("state key %q not found: %w", stateKey, err)
		}
		return fmt.Errorf("failed to get state from redis: %w", err)
	}

	if err := json.Unmarshal(data, state); err != nil {
		return fmt.Errorf("failed to unmarshal service state: %w", err)
	}

	return nil
}

func (r *RedisConnection) SaveState(ctx context.Context, state *ServiceState) (err error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if data, err := json.Marshal(state); err != nil {
		return err
	} else {
		cmd := r.client.Set(timeoutCtx, stateKey, data, 0)
		if cmd.Err() != nil {
			return cmd.Err()
		}
	}
	return nil
}
