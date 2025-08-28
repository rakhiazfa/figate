package model

type HealthCheckConfig struct {
	Path        string `json:"path" validate:"required"`
	Interval    int    `json:"interval" validate:"required,min=5000"`
	MaxFailures int    `json:"maxFailures" validate:"required,min=1"`
	Timeout     int    `json:"timeout" validate:"required,min=1000"`
}
