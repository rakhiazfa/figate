package model

type Service struct {
	Name                 string                 `json:"name"`
	Upstreams            []string               `json:"upstreams"`
	Routes               []string               `json:"routes"`
	TotalRouteCharacters int                    `json:"totalRouteCharacters"`
	Timeout              int                    `json:"timeout"`
	RetryAttemps         int                    `json:"retryAttemps"`
	RetryDelay           int                    `json:"retryDelay"`
	ReadBufferSize       int                    `json:"readBufferSize"`
	WriteBufferSize      int                    `json:"writeBufferSize"`
	DialDualStack        bool                   `json:"dialDualStack"`
	HealthCheck          *HealthCheckConfig     `json:"healthCheck,omitempty"`
	Headers              map[string]interface{} `json:"headers,omitempty"`
}

type Services = map[string]*Service
