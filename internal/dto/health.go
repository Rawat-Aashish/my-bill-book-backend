package dto

type HealthResponse struct {
	AppName   string `json:"appName"`
	Env       string `json:"environment"`
	Status    string `json:"status"`
	Database  string `json:"database"`
	Timestamp string `json:"timestamp"`
}
