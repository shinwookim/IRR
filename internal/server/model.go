package server

type HealthStatus struct {
	Body struct {
		Status string `json:"status" example:"ok"`
	}
}
