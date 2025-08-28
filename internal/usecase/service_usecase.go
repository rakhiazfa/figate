package usecase

import (
	"context"
	"sort"

	"github.com/gofiber/fiber/v3"
	"github.com/rakhiazfa/figate/internal/delivery/http/converter"
	"github.com/rakhiazfa/figate/internal/delivery/http/dto/request"
	"github.com/rakhiazfa/figate/internal/model"
	"github.com/rakhiazfa/figate/internal/repository"
)

type ServiceUsecase struct {
	serviceRepository *repository.ServiceRepository
}

func NewServiceUsecase(serviceRepository *repository.ServiceRepository) *ServiceUsecase {
	return &ServiceUsecase{serviceRepository}
}

func (u *ServiceUsecase) FindAll(ctx context.Context) ([]*model.Service, error) {
	mapServices, err := u.serviceRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	services := make([]*model.Service, 0)
	for _, service := range mapServices {
		services = append(services, service)
	}

	sort.Slice(services, func(i, j int) bool {
		return services[i].TotalRouteCharacters > services[j].TotalRouteCharacters
	})

	return services, nil
}

func (u *ServiceUsecase) Create(ctx context.Context, req *request.CreateServiceRequest) error {
	service := converter.CreateServiceRequestToService(req)

	return u.serviceRepository.Create(ctx, req.Key, service)
}

func (u *ServiceUsecase) FindByKey(ctx context.Context, key string) (*model.Service, error) {
	service, err := u.serviceRepository.FindByKey(ctx, key)
	if err != nil {
		return nil, err
	}

	if service == nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "Service not found")
	}

	return service, nil
}

func (u *ServiceUsecase) Update(ctx context.Context, key string, req *request.UpdateServiceRequest) error {
	service := converter.UpdateServiceRequestToService(req)

	return u.serviceRepository.Update(ctx, key, service)
}

func (u *ServiceUsecase) Delete(ctx context.Context, key string) error {
	return u.serviceRepository.Delete(ctx, key)
}
