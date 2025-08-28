package repository

import (
	"context"
	"fmt"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/rakhiazfa/figate/internal/constants"
	"github.com/rakhiazfa/figate/internal/model"
	"github.com/redis/go-redis/v9"
)

const ServiceRecordKey = "services"

type ServiceRepository struct {
	redisClient *redis.Client
}

func NewServiceRepository(redisClient *redis.Client) *ServiceRepository {
	return &ServiceRepository{redisClient}
}

func (r *ServiceRepository) FindAll(ctx context.Context) (model.Services, error) {
	result, err := r.redisClient.Get(ctx, ServiceRecordKey).Result()
	if err != nil {
		if err == redis.Nil {
			return make(model.Services), nil
		}

		return nil, err
	}

	var services model.Services
	if err := json.Unmarshal([]byte(result), &services); err != nil {
		return nil, err
	}

	return services, nil
}

func (r *ServiceRepository) Create(ctx context.Context, key string, service *model.Service) error {
	services, err := r.FindAll(ctx)
	if err != nil {
		return err
	}

	if _, exists := services[key]; exists {
		return fiber.NewError(fiber.StatusConflict, fmt.Sprintf("Service with key '%s' already exists", key))
	}

	services[key] = service

	return r.Save(ctx, services)
}

func (r *ServiceRepository) FindByKey(ctx context.Context, key string) (*model.Service, error) {
	services, err := r.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	service, exists := services[key]
	if !exists {
		return nil, nil
	}

	return service, nil
}

func (r *ServiceRepository) Update(ctx context.Context, key string, service *model.Service) error {
	services, err := r.FindAll(ctx)
	if err != nil {
		return err
	}

	if _, exists := services[key]; !exists {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("Service with key '%s' not found", key))
	}

	services[key] = service

	return r.Save(ctx, services)
}

func (r *ServiceRepository) Delete(ctx context.Context, key string) error {
	services, err := r.FindAll(ctx)
	if err != nil {
		return err
	}

	if _, exists := services[key]; !exists {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("Service with key '%s' not found", key))
	}

	delete(services, key)

	return r.Save(ctx, services)
}

func (r *ServiceRepository) Save(ctx context.Context, services model.Services) error {
	bytes, err := json.Marshal(services)
	if err != nil {
		return err
	}

	if err := r.redisClient.Set(ctx, ServiceRecordKey, bytes, 0).Err(); err != nil {
		return err
	}

	if err := r.redisClient.Publish(ctx, constants.RedisEventServicesUpdated, "updated").Err(); err != nil {
		return err
	}

	return nil
}
