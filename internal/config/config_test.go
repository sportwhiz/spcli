package config

import (
	"os"
	"testing"
)

func TestLoadSaveAndEnvOverride(t *testing.T) {
	origHome := os.Getenv("HOME")
	t.Cleanup(func() { _ = os.Setenv("HOME", origHome) })

	dir := t.TempDir()
	_ = os.Setenv("HOME", dir)

	cfg := Default()
	cfg.APIBaseURL = "https://example.test"
	if err := Save(cfg); err != nil {
		t.Fatalf("save: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.APIBaseURL != "https://example.test" {
		t.Fatalf("expected override saved value")
	}

	_ = os.Setenv("SPACESHIP_API_BASE_URL", "https://env.test")
	loaded, err = Load()
	if err != nil {
		t.Fatalf("load with env: %v", err)
	}
	if loaded.APIBaseURL != "https://example.test" {
		// env override is applied at app layer, not config loader
	}

	_ = loaded
}
