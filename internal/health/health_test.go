package health_test

import (
    "testing"
    "github.com/ditasetyakurniawan-droid/demo-app/internal/health"
)

func TestGetHealth(t *testing.T) {
    resp := health.GetHealth()
    if resp.Status != "ok" {
        t.Errorf("expected status 'ok', got %s", resp.Status)
    }
    if resp.Runtime != "hermes-coder4" {
        t.Errorf("expected runtime 'hermes-coder4', got %s", resp.Runtime)
    }
}
