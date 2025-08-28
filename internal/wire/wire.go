//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/wire"
	"github.com/rakhiazfa/figate/internal/config/application"
	"github.com/rakhiazfa/figate/internal/config/database"
	"github.com/rakhiazfa/figate/internal/config/logger"
	"github.com/rakhiazfa/figate/internal/delivery/http/handler"
	"github.com/rakhiazfa/figate/internal/delivery/http/middleware"
	"github.com/rakhiazfa/figate/internal/delivery/http/router"
	"github.com/rakhiazfa/figate/internal/repository"
	"github.com/rakhiazfa/figate/internal/usecase"
)

var serviceModule = wire.NewSet(
	repository.NewServiceRepository,
	usecase.NewServiceUsecase,
	handler.NewServiceHandler,
	router.NewServiceRouter,
)

func Bootstrap() *fiber.App {
	wire.Build(
		logger.New,
		handler.NewErrorHandler,
		database.NewRedisClient,
		serviceModule,
		repository.NewUpstreamStatusRepository,
		usecase.NewHealthCheckUsecase,
		middleware.NewProxyMiddleware,
		application.New,
	)

	return nil
}
