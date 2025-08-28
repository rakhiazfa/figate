package usecase

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3/log"
	"github.com/rakhiazfa/figate/internal/constants"
	"github.com/rakhiazfa/figate/internal/model"
	"github.com/rakhiazfa/figate/internal/repository"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type HealthCheckUsecase struct {
	mu                       sync.Mutex
	ongoingProcess           map[string]context.CancelFunc
	log                      *logrus.Logger
	redisClient              *redis.Client
	serviceRepository        *repository.ServiceRepository
	upstreamStatusRepository *repository.UpstreamStatusRepository
}

func NewHealthCheckUsecase(
	log *logrus.Logger,
	redisClient *redis.Client,
	serviceRepository *repository.ServiceRepository,
	upstreamStatusRepository *repository.UpstreamStatusRepository,
) *HealthCheckUsecase {
	return &HealthCheckUsecase{
		ongoingProcess:           make(map[string]context.CancelFunc),
		log:                      log,
		redisClient:              redisClient,
		serviceRepository:        serviceRepository,
		upstreamStatusRepository: upstreamStatusRepository,
	}
}

func (u *HealthCheckUsecase) GetHealthyUpstreams(ctx context.Context, service *model.Service) (healthyUpstreams []string) {
	for _, upstream := range service.Upstreams {
		status, err := u.upstreamStatusRepository.Get(ctx, upstream)
		if err != nil {
			u.log.Errorf("Failed to get upstream status %s: %+v", upstream, err)
			continue
		}

		if status == nil {
			continue
		}

		if status.IsHealthy {
			healthyUpstreams = append(healthyUpstreams, status.Upstream)
		}
	}

	u.log.Infof("Healthy upstreams %+v", healthyUpstreams)

	return
}

func (u *HealthCheckUsecase) Start(ctx context.Context) {
	u.log.Info("Health check scheduler is running")

	go u.watchServices(ctx)

	u.checkServices(ctx)
}

func (u *HealthCheckUsecase) watchServices(ctx context.Context) {
	subscriber := u.redisClient.Subscribe(ctx, constants.RedisEventServicesUpdated)
	defer subscriber.Close()

	for {
		_, err := subscriber.ReceiveMessage(ctx)
		if err != nil {
			u.log.Errorf("Failed to receive message from channel %s: %+v", constants.RedisEventServicesUpdated, err)
			continue
		}

		u.checkServices(ctx)
	}
}

func (u *HealthCheckUsecase) checkServices(ctx context.Context) {
	services, err := u.serviceRepository.FindAll(ctx)
	if err != nil {
		log.Errorf("Failed to get service list: %+v", err)
	}

	if len(services) <= 0 {
		for _, cancel := range u.ongoingProcess {
			cancel()
		}
	}

	for key, service := range services {
		u.mu.Lock()

		if cancel, ok := u.ongoingProcess[key]; ok {
			cancel()
		}

		checkServiceCtx, cancel := context.WithCancel(ctx)
		u.ongoingProcess[key] = cancel

		go u.checkService(checkServiceCtx, service)

		u.mu.Unlock()
	}
}

func (u *HealthCheckUsecase) checkService(ctx context.Context, service *model.Service) {
	if service.HealthCheck == nil {
		return
	}

	ticker := time.NewTicker(time.Duration(service.HealthCheck.Interval) * time.Millisecond)
	defer ticker.Stop()

	u.log.Infof("Starting health check for service %s", service.Name)

	for {
		select {
		case <-ctx.Done():
			u.log.Infof("Stopping health check for service %s: %+v", service.Name, ctx.Err())
			return
		case <-ticker.C:
			var wg sync.WaitGroup
			for _, upstream := range service.Upstreams {
				wg.Add(1)
				go u.checkUpstream(ctx, upstream, service.HealthCheck, &wg)
			}
			wg.Wait()
		}
	}
}

func (u *HealthCheckUsecase) checkUpstream(ctx context.Context, upstream string, healthCheckConfig *model.HealthCheckConfig, wg *sync.WaitGroup) {
	defer wg.Done()

	status, err := u.upstreamStatusRepository.Get(ctx, upstream)
	if err != nil {
		u.log.Errorf("Failed to get upstream status %s: %+v", upstream, err)
		return
	}

	if status == nil {
		status = &model.UpstreamStatus{
			Upstream:  upstream,
			Failures:  0,
			IsHealthy: false,
		}
	}

	url := fmt.Sprintf("%s%s", upstream, healthCheckConfig.Path)
	client := &http.Client{
		Timeout: time.Duration(healthCheckConfig.Timeout) * time.Millisecond,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		u.log.Errorf("Failed to create request for %s: %+v", url, err)
		return
	}

	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)

	if err != nil {
		u.log.Errorf("Failed to send HTTP request: %+v", err)
		u.handleHealthCheckFailure(ctx, healthCheckConfig, status, url, 0, duration)
		return
	}

	defer resp.Body.Close()

	if !(resp.StatusCode >= 200 && resp.StatusCode <= 299) {
		u.handleHealthCheckFailure(ctx, healthCheckConfig, status, url, resp.StatusCode, duration)
		return
	}

	u.handleHealthCheckSuccess(ctx, status, url, resp.StatusCode, duration)
}

func (u *HealthCheckUsecase) handleHealthCheckFailure(
	ctx context.Context,
	healthCheckConfig *model.HealthCheckConfig,
	status *model.UpstreamStatus,
	url string,
	statusCode int,
	duration time.Duration,
) {
	u.log.Warnf("%s unhealthy (status: %d, took: %s)", url, statusCode, duration)

	status.Failures++
	if status.Failures >= healthCheckConfig.MaxFailures {
		status.IsHealthy = false
	}

	u.saveUpstreamStatus(ctx, status)
}

func (u *HealthCheckUsecase) handleHealthCheckSuccess(
	ctx context.Context,
	status *model.UpstreamStatus,
	url string,
	statusCode int,
	duration time.Duration,
) {
	u.log.Infof("%s healthy (status: %d, took: %s)", url, statusCode, duration)

	status.Failures = 0
	status.IsHealthy = true

	u.saveUpstreamStatus(ctx, status)
}

func (u *HealthCheckUsecase) saveUpstreamStatus(ctx context.Context, status *model.UpstreamStatus) {
	if err := u.upstreamStatusRepository.Save(ctx, status); err != nil {
		u.log.Errorf("Failed to save upstream status for %s: %+v", status.Upstream, err)
	}
}
