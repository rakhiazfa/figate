package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/rakhiazfa/figate/internal/delivery/http/handler"
)

type ServiceRouter struct {
	serviceHandler *handler.ServiceHandler
}

func NewServiceRouter(serviceHandler *handler.ServiceHandler) *ServiceRouter {
	return &ServiceRouter{serviceHandler}
}

func (r *ServiceRouter) Load(api fiber.Router) {
	serviceRoute := api.Group("/services")

	serviceRoute.Get("", r.serviceHandler.FindAll)
	serviceRoute.Post("", r.serviceHandler.Create)
	serviceRoute.Get("/:key", r.serviceHandler.FindByKey)
	serviceRoute.Put("/:key", r.serviceHandler.Update)
	serviceRoute.Delete("/:key", r.serviceHandler.Delete)
}
