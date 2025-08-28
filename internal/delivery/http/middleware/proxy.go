package middleware

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/proxy"
	"github.com/rakhiazfa/figate/internal/model"
	"github.com/rakhiazfa/figate/internal/usecase"
	"github.com/rakhiazfa/figate/internal/utils"
	"github.com/rakhiazfa/figate/pkg/config"
)

type ProxyMiddleware struct {
	serviceUsecase     *usecase.ServiceUsecase
	healthCheckUsecase *usecase.HealthCheckUsecase
}

func NewProxyMiddleware(
	serviceUsecase *usecase.ServiceUsecase,
	healthCheckUsecase *usecase.HealthCheckUsecase,
) *ProxyMiddleware {
	return &ProxyMiddleware{serviceUsecase, healthCheckUsecase}
}

func (m *ProxyMiddleware) Handle(c fiber.Ctx) error {
	services, err := m.serviceUsecase.FindAll(c.RequestCtx())
	if err != nil {
		return err
	}

	service, err := m.resolveService(c, services)
	if err != nil {
		return err
	}

	proxyBalancer, err := m.createProxyBalancer(c.RequestCtx(), service)
	if err != nil {
		return err
	}

	if err := utils.Retry(service.RetryAttemps, func() error { return proxyBalancer(c) }, time.Duration(service.RetryDelay)*time.Millisecond); err != nil {
		return fiber.NewError(fiber.StatusServiceUnavailable, err.Error())
	}

	return nil
}

func (m *ProxyMiddleware) resolveService(c fiber.Ctx, services []*model.Service) (*model.Service, error) {
	for _, service := range services {
		for _, route := range service.Routes {
			if strings.HasPrefix(c.Path(), route) {
				return service, nil
			}
		}
	}

	return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("Route %s not found", c.Path()))
}

func (m *ProxyMiddleware) getHealthyUpstreams(ctx context.Context, service *model.Service) []string {
	enableHealthCheckScheduler := config.GetBool("ENABLE_HEALTH_CHECK_SCHEDULER", false)

	if !enableHealthCheckScheduler || service.HealthCheck == nil {
		return service.Upstreams
	}

	return m.healthCheckUsecase.GetHealthyUpstreams(ctx, service)
}

func (m *ProxyMiddleware) createProxyBalancer(ctx context.Context, service *model.Service) (fiber.Handler, error) {
	healthyUpstreams := m.getHealthyUpstreams(ctx, service)

	if len(healthyUpstreams) == 0 {
		return nil, fiber.NewError(fiber.StatusServiceUnavailable, "There is no healthy upstream")
	}

	proxyBalancer := proxy.Balancer(proxy.Config{
		Servers:         healthyUpstreams,
		Timeout:         time.Duration(service.Timeout) * time.Millisecond,
		ReadBufferSize:  service.ReadBufferSize,
		WriteBufferSize: service.WriteBufferSize,
		DialDualStack:   service.DialDualStack,
		ModifyRequest: func(c fiber.Ctx) error {
			for key, value := range service.Headers {
				c.Request().Header.Set(key, m.resolveProxyHeader(c, utils.ToString(value)))
			}

			return nil
		},
	})

	return proxyBalancer, nil
}

func (m *ProxyMiddleware) resolveProxyHeader(c fiber.Ctx, value string) string {
	configuredHeaders := map[string]string{
		"$http_upgrade": func() string {
			upgrade := c.Get("Upgrade")
			if upgrade == "" {
				upgrade = "close"
			}

			return upgrade
		}(),
		"$connection_upgrade": func() string {
			upgrade := c.Get("Upgrade")
			if upgrade == "" {
				return "close"
			}

			return "upgrade"
		}(),
		"$host":        c.Hostname(),
		"$remote_addr": c.IP(),
		"$proxy_add_x_forwarded_for": func() string {
			prev := c.Get("X-Forwarded-For")
			if prev != "" {
				return prev + ", " + c.IP()
			}

			return c.IP()
		}(),
		"$scheme": c.Scheme(),
	}

	if v, exists := configuredHeaders[value]; exists {
		return v
	}

	return value
}
