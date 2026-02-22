package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	DirName    = ".spcli"
	ConfigName = "config.json"
)

type Config struct {
	APIBaseURL         string `json:"api_base_url"`
	OutputDefault      string `json:"output_default"`
	SafetyRequireApply bool   `json:"safety_require_apply"`
	TimeoutSeconds     int    `json:"timeout_seconds"`
	RetryAttempts      int    `json:"retry_attempts"`
	RetryDelayMs       int    `json:"retry_delay_ms"`
	DefaultYears       int    `json:"default_years"`
}

func Default() *Config {
	return &Config{
		APIBaseURL:         "https://spaceship.dev",
		OutputDefault:      "json",
		SafetyRequireApply: true,
		TimeoutSeconds:     25,
		RetryAttempts:      4,
		RetryDelayMs:       250,
		DefaultYears:       1,
	}
}

func HomeDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, DirName), nil
}

func Path() (string, error) {
	home, err := HomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ConfigName), nil
}

func EnsureDir() (string, error) {
	dir, err := HomeDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	cfg := Default()
	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if len(raw) == 0 {
		return cfg, nil
	}
	if err := json.Unmarshal(raw, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func Save(cfg *Config) error {
	if cfg == nil {
		cfg = Default()
	}
	if _, err := EnsureDir(); err != nil {
		return err
	}
	path, err := Path()
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o600)
}
