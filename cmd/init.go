package cmd

import (
	"strings"

	"github.com/sportwhiz/spcli/internal/app"
	"github.com/sportwhiz/spcli/internal/config"
)

func runInit(rt *app.Runtime, args []string) error {
	if len(args) > 0 && isHelpToken(args[0]) {
		return emitSuccess(rt, "init", map[string]any{
			"usage": "spcli init [--api-base-url URL] [--output json|ndjson] [--safety-require-apply true|false] [--timeout-seconds N] [--retry-attempts N] [--retry-delay-ms N] [--store-keychain --api-key KEY --api-secret SECRET]",
		}, "", "", "", false)
	}
	flags, _ := parseFlags(args)
	updated := false

	if v := strings.TrimSpace(flags["api-base-url"]); v != "" {
		rt.Cfg.APIBaseURL = v
		updated = true
	}
	if v := strings.TrimSpace(flags["output"]); v != "" {
		rt.Cfg.OutputDefault = v
		updated = true
	}
	if v := strings.TrimSpace(flags["safety-require-apply"]); v != "" {
		rt.Cfg.SafetyRequireApply = parseBoolFlag(flags, "safety-require-apply")
		updated = true
	}
	if v := parseIntFlag(flags, "timeout-seconds", rt.Cfg.TimeoutSeconds); v != rt.Cfg.TimeoutSeconds {
		rt.Cfg.TimeoutSeconds = v
		updated = true
	}
	if v := parseIntFlag(flags, "retry-attempts", rt.Cfg.RetryAttempts); v != rt.Cfg.RetryAttempts {
		rt.Cfg.RetryAttempts = v
		updated = true
	}
	if v := parseIntFlag(flags, "retry-delay-ms", rt.Cfg.RetryDelayMs); v != rt.Cfg.RetryDelayMs {
		rt.Cfg.RetryDelayMs = v
		updated = true
	}

	if parseBoolFlag(flags, "store-keychain") {
		key := strings.TrimSpace(flags["api-key"])
		secret := strings.TrimSpace(flags["api-secret"])
		if err := app.StoreCredentialsInKeychain(key, secret); err != nil {
			return emitError(rt, "init", err)
		}
	}

	if updated {
		if err := config.Save(rt.Cfg); err != nil {
			return emitError(rt, "init", err)
		}
	}

	path, _ := config.Path()
	return emitSuccess(rt, "init", map[string]any{
		"updated":     updated,
		"config_path": path,
		"config":      rt.Cfg,
	}, "", "", "", false)
}
