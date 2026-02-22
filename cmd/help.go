package cmd

import (
	"fmt"
	"github.com/sportwhiz/spcli/internal/app"
)

func runHelp(rt *app.Runtime, _ []string) error {
	commands := []string{"init", "domains", "contacts", "dns-records", "sellerhub", "async", "version", "help"}
	if rt != nil {
		return emitSuccess(rt, "help", map[string]any{
			"commands": commands,
		}, "", "", "", false)
	}
	fmt.Printf("spcli commands:\n")
	for _, cmd := range commands {
		fmt.Printf("  %s\n", cmd)
	}
	return nil
}
