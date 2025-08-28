package repository

import (
	"context"
	"fmt"

	"github.com/goccy/go-json"
	"github.com/rakhiazfa/figate/internal/model"
	"github.com/redis/go-redis/v9"
)

const UpstreamStatusKey = "upstreams"

type UpstreamStatusRepository struct {
	redisClient *redis.Client
}

func NewUpstreamStatusRepository(redisClient *redis.Client) *UpstreamStatusRepository {
	return &UpstreamStatusRepository{redisClient}
}

func (r *UpstreamStatusRepository) Get(ctx context.Context, upstream string) (*model.UpstreamStatus, error) {
	key := fmt.Sprintf("%s:%s", UpstreamStatusKey, upstream)

	result, err := r.redisClient.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}

		return nil, err
	}

	var upstreamStatus model.UpstreamStatus
	if err := json.Unmarshal([]byte(result), &upstreamStatus); err != nil {
		return nil, err
	}

	return &upstreamStatus, nil
}

func (r *UpstreamStatusRepository) Save(ctx context.Context, upstreamStatus *model.UpstreamStatus) error {
	key := fmt.Sprintf("%s:%s", UpstreamStatusKey, upstreamStatus.Upstream)

	bytes, err := json.Marshal(upstreamStatus)
	if err != nil {
		return err
	}

	return r.redisClient.Set(ctx, key, bytes, 0).Err()
}
