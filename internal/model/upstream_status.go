package model

type UpstreamStatus struct {
	Upstream  string `json:"upstream"`
	Failures  int    `json:"failures"`
	IsHealthy bool   `json:"isHealthy"`
}
