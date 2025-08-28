package converter

import (
	"sort"
	"strings"

	"github.com/rakhiazfa/figate/internal/delivery/http/dto/request"
	"github.com/rakhiazfa/figate/internal/delivery/http/dto/response"
	"github.com/rakhiazfa/figate/internal/model"
)

func CreateServiceRequestToService(req *request.CreateServiceRequest) *model.Service {
	sort.Slice(req.Routes, func(i, j int) bool {
		return len(req.Routes[i]) > len(req.Routes[j])
	})

	combinedRoutes := strings.Join(req.Routes, "")

	timeout := 1000
	retryAttemps := 3
	retryDelay := 1000
	readBufferSize := 0
	writeBufferSize := 0
	dialDualStack := false

	if req.Timeout != nil {
		timeout = *req.Timeout
	}
	if req.RetryAttemps != nil {
		retryAttemps = *req.RetryAttemps
	}
	if req.RetryDelay != nil {
		retryDelay = *req.RetryDelay
	}
	if req.ReadBufferSize != nil {
		readBufferSize = *req.ReadBufferSize
	}
	if req.WriteBufferSize != nil {
		writeBufferSize = *req.WriteBufferSize
	}
	if req.DialDualStack != nil {
		dialDualStack = *req.DialDualStack
	}

	return &model.Service{
		Name:                 req.Name,
		Upstreams:            req.Upstreams,
		Routes:               req.Routes,
		TotalRouteCharacters: len(combinedRoutes),
		Timeout:              timeout,
		RetryAttemps:         retryAttemps,
		RetryDelay:           retryDelay,
		ReadBufferSize:       readBufferSize,
		WriteBufferSize:      writeBufferSize,
		DialDualStack:        dialDualStack,
		HealthCheck:          req.HealthCheck,
		Headers:              req.Headers,
	}
}

func UpdateServiceRequestToCreateServiceRequest(req *request.UpdateServiceRequest) *request.CreateServiceRequest {
	return &request.CreateServiceRequest{
		Name:            req.Name,
		Upstreams:       req.Upstreams,
		Routes:          req.Routes,
		Timeout:         req.Timeout,
		RetryAttemps:    req.RetryAttemps,
		RetryDelay:      req.RetryDelay,
		ReadBufferSize:  req.ReadBufferSize,
		WriteBufferSize: req.WriteBufferSize,
		DialDualStack:   req.DialDualStack,
		HealthCheck:     req.HealthCheck,
		Headers:         req.Headers,
	}
}

func UpdateServiceRequestToService(req *request.UpdateServiceRequest) *model.Service {
	return CreateServiceRequestToService(
		UpdateServiceRequestToCreateServiceRequest(req),
	)
}

func ServiceToServiceResponse(model *model.Service) *response.ServiceResponse {
	return &response.ServiceResponse{
		Name:            model.Name,
		Upstreams:       model.Upstreams,
		Routes:          model.Routes,
		Timeout:         model.Timeout,
		RetryAttemps:    model.RetryAttemps,
		RetryDelay:      model.RetryDelay,
		ReadBufferSize:  model.ReadBufferSize,
		WriteBufferSize: model.WriteBufferSize,
		DialDualStack:   model.DialDualStack,
		HealthCheck:     model.HealthCheck,
	}
}

func ListOfServiceToListOfServiceResponse(models []*model.Service) []*response.ServiceResponse {
	responses := make([]*response.ServiceResponse, 0)

	for _, model := range models {
		responses = append(responses, ServiceToServiceResponse(model))
	}

	return responses
}
