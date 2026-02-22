package app

import (
	"os"
	"testing"

	"github.com/sportwhiz/spcli/internal/config"
)

func TestApplyEnvOverrides(t *testing.T) {
	cfg := config.Default()
	_ = os.Setenv("SPACESHIP_API_BASE_URL", "api.test")
	_ = os.Setenv("SPACESHIP_OUTPUT", "ndjson")
	_ = os.Setenv("SPACESHIP_SAFETY_REQUIRE_APPLY", "false")
	_ = os.Setenv("SPACESHIP_TIMEOUT_SECONDS", "42")
	applyEnvOverrides(cfg)
	if cfg.APIBaseURL != "api.test" {
		t.Fatalf("expected api base override")
	}
	if cfg.OutputDefault != "ndjson" {
		t.Fatalf("expected output override")
	}
	if cfg.SafetyRequireApply {
		t.Fatalf("expected apply disabled")
	}
	if cfg.TimeoutSeconds != 42 {
		t.Fatalf("expected timeout override")
	}
}
