package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sportwhiz/spcli/internal/app"
	apperr "github.com/sportwhiz/spcli/internal/errors"
	"github.com/sportwhiz/spcli/internal/services"
	"github.com/sportwhiz/spcli/internal/spaceship"
)

type globalFlags struct {
	json   bool
	ndjson bool
	quiet  bool
}

type runtimeFlags struct {
	apply       bool
	autoApprove bool
}

func parseGlobalFlags(args []string) (globalFlags, []string, error) {
	g := globalFlags{}
	rest := []string{}
	for _, raw := range args {
		switch raw {
		case "--json":
			g.json = true
		case "--ndjson":
			g.ndjson = true
		case "--quiet":
			g.quiet = true
		default:
			rest = append(rest, raw)
		}
	}
	return g, rest, nil
}

func parseFlags(args []string) (map[string]string, []string) {
	flags := map[string]string{}
	rest := []string{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "--") {
			rest = append(rest, arg)
			continue
		}
		raw := strings.TrimPrefix(arg, "--")
		if strings.Contains(raw, "=") {
			parts := strings.SplitN(raw, "=", 2)
			flags[parts[0]] = parts[1]
			continue
		}
		if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
			flags[raw] = args[i+1]
			i++
			continue
		}
		flags[raw] = "true"
	}
	return flags, rest
}

func parseIntFlag(flags map[string]string, key string, def int) int {
	if v := strings.TrimSpace(flags[key]); v != "" {
		var parsed int
		if _, err := fmt.Sscanf(v, "%d", &parsed); err == nil {
			return parsed
		}
	}
	return def
}

func parseDurationFlag(flags map[string]string, key string, def time.Duration) time.Duration {
	if v := strings.TrimSpace(flags[key]); v != "" {
		if parsed, err := time.ParseDuration(v); err == nil {
			return parsed
		}
	}
	return def
}

func parseBoolFlag(flags map[string]string, key string) bool {
	v := strings.ToLower(strings.TrimSpace(flags[key]))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func parseJSON(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]any{}, nil
	}
	var out any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, &apperr.AppError{Code: apperr.CodeValidation, Message: "invalid json payload", Cause: err}
	}
	return out, nil
}

func runtimeFlagsFromArgs(args []string) (runtimeFlags, map[string]string, []string) {
	flags, rest := parseFlags(args)
	return runtimeFlags{
		apply:       parseBoolFlag(flags, "apply"),
		autoApprove: parseBoolFlag(flags, "auto-approve"),
	}, flags, rest
}

func payloadFromArgs(flags map[string]string) (any, error) {
	raw, ok := flags["payload"]
	if !ok {
		return map[string]any{}, nil
	}
	return parseJSON(raw)
}

func requirePayload(flags map[string]string) (any, error) {
	raw, ok := flags["payload"]
	if !ok || strings.TrimSpace(raw) == "" {
		return nil, &apperr.AppError{Code: apperr.CodeValidation, Message: "payload is required for this command"}
	}
	return parseJSON(raw)
}

func payloadFromPositional(positional []string) (string, error) {
	if len(positional) == 0 {
		return "", &apperr.AppError{Code: apperr.CodeValidation, Message: "missing required positional arguments"}
	}
	return positional[0], nil
}

func asAppError(err error) *apperr.AppError {
	if err == nil {
		return nil
	}
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return &apperr.AppError{Code: apperr.CodeProvider, Message: err.Error()}
}

func emitSuccess(rt *app.Runtime, command string, result any, asyncID, asyncStatus, asyncType string, waited bool) error {
	if rt.Quiet {
		return nil
	}
	if rt.NDJSON {
		if items, ok := result.([]any); ok {
			return rt.Out.EmitNDJSON(command, rt.RequestID, items, asyncID, asyncStatus, asyncType, waited)
		}
		return rt.Out.EmitNDJSON(command, rt.RequestID, []any{result}, asyncID, asyncStatus, asyncType, waited)
	}
	return rt.Out.EmitJSON(command, rt.RequestID, result, nil, asyncID, asyncStatus, asyncType, waited)
}

func emitError(rt *app.Runtime, command string, err error) error {
	appErr := asAppError(err)
	if rt == nil || rt.Quiet {
		return appErr
	}
	_ = rt.Out.EmitJSON(command, rt.RequestID, nil, appErr, "", "", "", false)
	return appErr
}

func isHelpToken(tok string) bool {
	return tok == "help" || tok == "--help" || tok == "-h"
}

func mustHaveArg(vals []string, idx int) (string, error) {
	if len(vals) <= idx {
		return "", &apperr.AppError{Code: apperr.CodeValidation, Message: "missing required argument"}
	}
	return vals[idx], nil
}

func commaSeparated(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	p := strings.Split(raw, ",")
	out := make([]string, 0, len(p))
	for _, item := range p {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func defaultWaitFlags() (time.Duration, time.Duration) {
	return 30 * time.Second, 1 * time.Second
}

func serviceFromRuntime(rt *app.Runtime) (*services.Service, error) {
	client, err := spaceship.NewHTTPClient(spaceship.ClientConfig{
		BaseURL:   app.BaseURL(rt.Cfg),
		APIKey:    rt.Creds.APIKey(),
		APISecret: rt.Creds.APISecret(),
		Timeout:   time.Duration(maxInt(rt.Cfg.TimeoutSeconds, 1)) * time.Second,
	})
	if err != nil {
		return nil, err
	}
	return services.New(rt, client), nil
}

func maxInt(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}
