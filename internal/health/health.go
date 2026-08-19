package health

// HealthResponse represents a simple health check response
type HealthResponse struct {
    Status  string `json:"status"`
    Runtime string `json:"runtime"`
}

// GetHealth returns a HealthResponse with status "ok" and runtime "hermes-coder4"
func GetHealth() HealthResponse {
    return HealthResponse{Status: "ok", Runtime: "hermes-coder4"}
}
