package cmd

import (
	"fmt"
	"time"

	"github.com/sportwhiz/spcli/internal/app"
	apperr "github.com/sportwhiz/spcli/internal/errors"
	"github.com/sportwhiz/spcli/internal/services"
	"github.com/sportwhiz/spcli/internal/spaceship"
)

func runAsync(rt *app.Runtime, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "async help", map[string]any{
			"subcommands": []string{"get", "wait", "watch"},
		}, "", "", "", false)
	}
	svc, err := serviceFromRuntime(rt)
	if err != nil {
		return emitError(rt, "async", err)
	}
	switch args[0] {
	case "get":
		return runAsyncGet(rt, svc, args[1:])
	case "wait":
		return runAsyncWait(rt, svc, args[1:], false)
	case "watch":
		return runAsyncWait(rt, svc, args[1:], true)
	default:
		return emitError(rt, "async", fmt.Errorf("unknown async subcommand %q", args[0]))
	}
}

func runAsyncGet(rt *app.Runtime, svc *services.Service, args []string) error {
	id, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "async get", err)
	}
	out, err := svc.AsyncGet(rt.Ctx, id)
	if err != nil {
		return emitError(rt, "async get", err)
	}
	return emitSuccess(rt, "async get", out, id, out.Status, out.Type, false)
}

func runAsyncWait(rt *app.Runtime, svc *services.Service, args []string, watch bool) error {
	flags, positional := parseFlags(args)
	id, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "async wait", err)
	}
	timeout := parseDurationFlag(flags, "timeout", 60*time.Second)
	interval := parseDurationFlag(flags, "interval", 1*time.Second)
	maxIterations := parseIntFlag(flags, "max-iterations", 0)
	deadline := time.Now().Add(timeout)
	iteration := 0
	for {
		iteration++
		state, err := svc.AsyncGet(rt.Ctx, id)
		if err != nil {
			return emitError(rt, "async wait", err)
		}
		if state.Status == "success" {
			return emitSuccess(rt, "async wait", state, id, state.Status, state.Type, true)
		}
		if state.Status == "failed" {
			fail := &spaceship.AsyncOperation{
				Status:  "failed",
				Type:    state.Type,
				Details: state.Details,
			}
			return emitSuccess(rt, "async wait", fail, id, state.Status, state.Type, true)
		}
		if watch && maxIterations > 0 && iteration >= maxIterations {
			return emitError(rt, "async wait", &apperr.AppError{Code: apperr.CodeAsyncTimeout, Message: "watch max-iterations reached without completion"})
		}
		if time.Now().After(deadline) {
			return emitError(rt, "async wait", &apperr.AppError{Code: apperr.CodeAsyncTimeout, Message: "async wait timed out"})
		}
		time.Sleep(interval)
	}
}
