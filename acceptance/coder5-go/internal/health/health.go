package health

// HealthResponse represents a simple health check response.
// It contains a status and a runtime string.
// The package name intentionally matches the directory for
// a tidy import path: example.com/coder5-acceptance/internal/health.
//
// Note: No external dependencies are used.
type HealthResponse struct {
	Status  string
	Runtime string
}

// GetHealth returns a HealthResponse with hardcoded values.
// The function is very small but serves as a proved example of
// a minimal Go module that can be built, tested and scanned.
func GetHealth() HealthResponse {
	return HealthResponse{Status: "ok", Runtime: "hermes-coder5"}
}
