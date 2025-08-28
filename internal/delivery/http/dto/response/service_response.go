package response

import "github.com/rakhiazfa/figate/internal/model"

type ServiceResponse struct {
	Name            string                   `json:"name"`
	Upstreams       []string                 `json:"upstreams"`
	Routes          []string                 `json:"routes"`
	Timeout         int                      `json:"timeout"`
	RetryAttemps    int                      `json:"retryAttemps"`
	RetryDelay      int                      `json:"retryDelay"`
	ReadBufferSize  int                      `json:"readBufferSize"`
	WriteBufferSize int                      `json:"writeBufferSize"`
	DialDualStack   bool                     `json:"dialDualStack"`
	HealthCheck     *model.HealthCheckConfig `json:"healthCheck,omitempty"`
}
