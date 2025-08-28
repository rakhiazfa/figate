package application

import (
	"context"

	"github.com/goccy/go-json"
	"github.com/sirupsen/logrus"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/rakhiazfa/figate/internal/constants"
	"github.com/rakhiazfa/figate/internal/delivery/http/handler"
	"github.com/rakhiazfa/figate/internal/delivery/http/middleware"
	"github.com/rakhiazfa/figate/internal/delivery/http/router"
	"github.com/rakhiazfa/figate/internal/usecase"
	"github.com/rakhiazfa/figate/pkg/config"
	"github.com/rakhiazfa/figate/pkg/validator"
)

func New(
	log *logrus.Logger,
	errorHandler *handler.ErrorHandler,
	serviceRouter *router.ServiceRouter,
	healthCheckUsecase *usecase.HealthCheckUsecase,
	proxyMiddleware *middleware.ProxyMiddleware,
) *fiber.App {
	app := fiber.New(fiber.Config{
		JSONEncoder:     json.Marshal,
		JSONDecoder:     json.Unmarshal,
		StructValidator: validator.New(),
		CaseSensitive:   true,
		StrictRouting:   true,
		ErrorHandler:    errorHandler.Handle,
		AppName:         config.Get("APP_NAME", "Gateway"),
	})

	app.Use(requestid.New())
	app.Use(logger.New(logger.Config{
		Format: "[PID - ${pid}] [${time}] ${status} - ${method} ${path} ${latency}\n",
	}))
	app.Use(recoverer.New(recoverer.Config{
		EnableStackTrace: config.Get("APP_ENV", "local") != constants.EnvironmentProduction,
	}))

	apiRoute := app.Group("/_/api")

	serviceRouter.Load(apiRoute)

	app.Use(proxyMiddleware.Handle)

	enableHealthCheckScheduler := config.GetBool("ENABLE_HEALTH_CHECK_SCHEDULER", false)
	if enableHealthCheckScheduler && !fiber.IsChild() {
		go healthCheckUsecase.Start(context.Background())
	}

	return app
}
