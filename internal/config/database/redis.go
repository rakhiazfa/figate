package database

import (
	"context"
	"fmt"

	"github.com/rakhiazfa/figate/pkg/config"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

func NewRedisClient(log *logrus.Logger) *redis.Client {
	addr := fmt.Sprintf("%s:%d", config.Get("REDIS_HOST", "127.0.0.1"), config.GetInt("REDIS_PORT", 6379))

	redisClient := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: config.Get("REDIS_PASSWORD", ""),
		DB:       config.GetInt("REDIS_DB", 0),
	})

	_, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("Could not connect to redis: %+v", err)
	}

	return redisClient
}
