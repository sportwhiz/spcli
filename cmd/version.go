package cmd

import (
	"github.com/sportwhiz/spcli/internal/app"
)

var version = "0.1.0"

func runVersion(rt *app.Runtime, _ []string) error {
	return emitSuccess(rt, "version", map[string]any{
		"command": "spcli",
		"version": version,
	}, "", "", "", false)
}
