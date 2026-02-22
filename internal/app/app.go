package app

import (
	"context"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/sportwhiz/spcli/internal/config"
	apperr "github.com/sportwhiz/spcli/internal/errors"
	"github.com/sportwhiz/spcli/internal/output"
	"github.com/sportwhiz/spcli/internal/rate"
)

type Credentials struct {
	key    string
	secret string
}

func (c Credentials) APIKey() string    { return c.key }
func (c Credentials) APISecret() string { return c.secret }

type Runtime struct {
	Ctx       context.Context
	Cfg       *config.Config
	Creds     Credentials
	Out       *output.Writer
	ErrOut    io.Writer
	Limiter   *rate.Limiter
	JSON      bool
	NDJSON    bool
	Quiet     bool
	RequestID string
}

func NewRuntime(ctx context.Context, stdout, stderr io.Writer, jsonMode, ndjsonMode, quiet bool, requestID string) (*Runtime, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed loading config", err)
	}
	applyEnvOverrides(cfg)

	creds, err := LoadCredentials()
	if err != nil {
		return nil, err
	}

	rpm := cfg.RetryAttempts
	if rpm <= 0 {
		rpm = 4
	}
	return &Runtime{
		Ctx:       ctx,
		Cfg:       cfg,
		Creds:     creds,
		Out:       output.NewWriter(stdout),
		ErrOut:    stderr,
		Limiter:   rate.NewLimiter(rpm),
		JSON:      jsonMode,
		NDJSON:    ndjsonMode,
		Quiet:     quiet,
		RequestID: requestID,
	}, nil
}

func applyEnvOverrides(cfg *config.Config) {
	if cfg == nil {
		return
	}
	if v := strings.TrimSpace(os.Getenv("SPACESHIP_API_BASE_URL")); v != "" {
		cfg.APIBaseURL = v
	}
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("SPACESHIP_OUTPUT"))); v != "" {
		cfg.OutputDefault = v
	}
	if v := strings.TrimSpace(os.Getenv("SPACESHIP_SAFETY_REQUIRE_APPLY")); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			cfg.SafetyRequireApply = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("SPACESHIP_TIMEOUT_SECONDS")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			cfg.TimeoutSeconds = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("SPACESHIP_RETRY_ATTEMPTS")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			cfg.RetryAttempts = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("SPACESHIP_RETRY_DELAY_MS")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			cfg.RetryDelayMs = parsed
		}
	}
}

func LoadCredentials() (Credentials, error) {
	key := strings.TrimSpace(os.Getenv("SPACESHIP_API_KEY"))
	secret := strings.TrimSpace(os.Getenv("SPACESHIP_API_SECRET"))
	if key != "" && secret != "" {
		return Credentials{key: key, secret: secret}, nil
	}
	if runtime.GOOS == "darwin" {
		key = strings.TrimSpace(keychainRead("spcli_api_key"))
		secret = strings.TrimSpace(keychainRead("spcli_api_secret"))
		if key != "" && secret != "" {
			return Credentials{key: key, secret: secret}, nil
		}
	}
	return Credentials{}, &apperr.AppError{Code: apperr.CodeAuth, Message: "missing Spaceship credentials; set SPACESHIP_API_KEY and SPACESHIP_API_SECRET or store in keychain"}
}

func BaseURL(cfg *config.Config) string {
	if cfg == nil || strings.TrimSpace(cfg.APIBaseURL) == "" {
		return "https://spaceship.dev"
	}
	base := strings.TrimSpace(cfg.APIBaseURL)
	if strings.HasPrefix(base, "http://") || strings.HasPrefix(base, "https://") {
		return strings.TrimSuffix(base, "/")
	}
	return "https://" + strings.TrimSuffix(base, "/")
}

func StoreCredentialsInKeychain(key, secret string) error {
	if runtime.GOOS != "darwin" {
		return &apperr.AppError{Code: apperr.CodeValidation, Message: "keychain storage is only supported on macOS"}
	}
	if strings.TrimSpace(key) == "" || strings.TrimSpace(secret) == "" {
		return &apperr.AppError{Code: apperr.CodeValidation, Message: "api-key and api-secret are required"}
	}
	if err := addToKeychain("spcli_api_key", key); err != nil {
		return err
	}
	if err := addToKeychain("spcli_api_secret", secret); err != nil {
		return err
	}
	return nil
}

func addToKeychain(account, value string) error {
	out, err := exec.Command("security", "add-generic-password", "-U", "-s", "spcli", "-a", account, "-w", value).CombinedOutput()
	if err != nil {
		return &apperr.AppError{Code: apperr.CodeInternal, Message: "failed storing credentials", Details: map[string]any{"stderr": strings.TrimSpace(string(out))}, Cause: err}
	}
	return nil
}

func keychainRead(account string) string {
	out, err := exec.Command("security", "find-generic-password", "-s", "spcli", "-a", account, "-w").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
