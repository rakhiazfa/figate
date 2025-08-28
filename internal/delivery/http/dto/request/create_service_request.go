package request

import "github.com/rakhiazfa/figate/internal/model"

type CreateServiceRequest struct {
	Key             string                   `json:"key" validate:"required,serviceKey,max=100"`
	Name            string                   `json:"name" validate:"required,max=255"`
	Upstreams       []string                 `json:"upstreams" validate:"required,min=1,dive,url"`
	Routes          []string                 `json:"routes" validate:"required,min=1"`
	Timeout         *int                     `json:"timeout" validate:"omitempty,min=1"`
	RetryAttemps    *int                     `json:"retryAttemps" validate:"omitempty,min=1"`
	RetryDelay      *int                     `json:"retryDelay" validate:"omitempty,min=1"`
	ReadBufferSize  *int                     `json:"readBufferSize" validate:"omitempty,min=0"`
	WriteBufferSize *int                     `json:"writeBufferSize" validate:"omitempty,min=0"`
	DialDualStack   *bool                    `json:"dialDualStack" validate:"omitempty"`
	HealthCheck     *model.HealthCheckConfig `json:"healthCheck,omitempty" validate:"omitempty"`
	Headers         map[string]interface{}   `json:"headers,omitempty" validate:"omitempty"`
}
