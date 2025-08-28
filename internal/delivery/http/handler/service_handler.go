package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/rakhiazfa/figate/internal/delivery/http/converter"
	"github.com/rakhiazfa/figate/internal/delivery/http/dto/request"
	"github.com/rakhiazfa/figate/internal/usecase"
)

type ServiceHandler struct {
	serviceUsecase *usecase.ServiceUsecase
}

func NewServiceHandler(serviceUsecase *usecase.ServiceUsecase) *ServiceHandler {
	return &ServiceHandler{serviceUsecase}
}

func (h *ServiceHandler) FindAll(c fiber.Ctx) error {
	services, err := h.serviceUsecase.FindAll(c.RequestCtx())
	if err != nil {
		return err
	}

	return c.JSON(converter.ListOfServiceToListOfServiceResponse(services))
}

func (h *ServiceHandler) Create(c fiber.Ctx) error {
	var req request.CreateServiceRequest
	if err := c.Bind().Body(&req); err != nil {
		return err
	}

	if err := h.serviceUsecase.Create(c.RequestCtx(), &req); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Successfully added new service",
	})
}

func (h *ServiceHandler) FindByKey(c fiber.Ctx) error {
	service, err := h.serviceUsecase.FindByKey(c.RequestCtx(), c.Params("key"))
	if err != nil {
		return err
	}

	return c.JSON(service)
}

func (h *ServiceHandler) Update(c fiber.Ctx) error {
	var req request.UpdateServiceRequest
	if err := c.Bind().Body(&req); err != nil {
		return err
	}

	if err := h.serviceUsecase.Update(c.RequestCtx(), c.Params("key"), &req); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Service updated successfully",
	})
}

func (h *ServiceHandler) Delete(c fiber.Ctx) error {
	if err := h.serviceUsecase.Delete(c.RequestCtx(), c.Params("key")); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"message": "Service deleted successfully",
	})
}
