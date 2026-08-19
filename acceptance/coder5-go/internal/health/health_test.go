package health

import "testing"

func TestGetHealth(t *testing.T) {
	resp := GetHealth()
	if resp.Status != "ok" {
		t.Fatalf("expected status 'ok', got %q", resp.Status)
	}
	if resp.Runtime != "hermes-coder5" {
		t.Fatalf("expected runtime 'hermes-coder5', got %q", resp.Runtime)
	}
}
