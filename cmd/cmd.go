package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sportwhiz/spcli/internal/app"
	apperr "github.com/sportwhiz/spcli/internal/errors"
)

func Execute() {
	if err := run(os.Args[1:]); err != nil {
		os.Exit(apperr.ExitCode(err))
	}
}

func run(args []string) error {
	g, rest, err := parseGlobalFlags(args)
	if err != nil {
		return err
	}
	if len(rest) == 0 || isHelpToken(rest[0]) {
		return runHelp(nil, nil)
	}
	rt, err := app.NewRuntime(context.Background(), os.Stdout, os.Stderr, g.json, g.ndjson, g.quiet, requestID())
	if err != nil {
		return err
	}
	if !g.json && !g.ndjson && strings.EqualFold(rt.Cfg.OutputDefault, "ndjson") {
		rt.NDJSON = true
	}
	switch rest[0] {
	case "init":
		return runInit(rt, rest[1:])
	case "domains":
		return runDomains(rt, rest[1:])
	case "contacts":
		return runContacts(rt, rest[1:])
	case "dns-records":
		return runDNSRecords(rt, rest[1:])
	case "sellerhub":
		return runSellerHub(rt, rest[1:])
	case "async":
		return runAsync(rt, rest[1:])
	case "version":
		return runVersion(rt, rest[1:])
	case "help":
		return runHelp(rt, rest[1:])
	default:
		err := &apperr.AppError{Code: apperr.CodeValidation, Message: fmt.Sprintf("unknown command: %s", rest[0])}
		_ = emitError(rt, "spcli", err)
		return err
	}
}

func requestID() string {
	return fmt.Sprintf("spcli-%d", time.Now().UnixNano())
}
