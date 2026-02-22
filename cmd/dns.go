package cmd

import (
	"fmt"

	"github.com/sportwhiz/spcli/internal/app"
	"github.com/sportwhiz/spcli/internal/services"
)

func runDNSRecords(rt *app.Runtime, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "dns-records help", map[string]any{
			"subcommands": []string{"list", "save", "delete"},
		}, "", "", "", false)
	}
	svc, err := serviceFromRuntime(rt)
	if err != nil {
		return emitError(rt, "dns-records", err)
	}

	switch args[0] {
	case "list":
		return runDNSList(rt, svc, args[1:])
	case "save":
		return runDNSSave(rt, svc, args[1:])
	case "delete":
		return runDNSDelete(rt, svc, args[1:])
	default:
		return emitError(rt, "dns-records", fmt.Errorf("unknown dns-records subcommand %q", args[0]))
	}
}

func runDNSList(rt *app.Runtime, svc *services.Service, args []string) error {
	domain, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "dns-records list", err)
	}
	out, err := svc.DNSRecordsList(rt.Ctx, domain)
	if err != nil {
		return emitError(rt, "dns-records list", err)
	}
	return emitSuccess(rt, "dns-records list", out, "", "", "", false)
}

func runDNSSave(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "dns-records save", err)
	}
	payload, err := requirePayload(flags)
	if err != nil {
		return emitError(rt, "dns-records save", err)
	}
	runFlags, _, _ := runtimeFlagsFromArgs(args)
	out, err := svc.DNSRecordsSave(rt.Ctx, domain, payload, safeExecute(rt, runFlags), runFlags.autoApprove)
	if err != nil {
		return emitError(rt, "dns-records save", err)
	}
	return emitSuccess(rt, "dns-records save", out, "", "", "", false)
}

func runDNSDelete(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "dns-records delete", err)
	}
	payload, err := requirePayload(flags)
	if err != nil {
		return emitError(rt, "dns-records delete", err)
	}
	runFlags, _, _ := runtimeFlagsFromArgs(args)
	out, err := svc.DNSRecordsDelete(rt.Ctx, domain, payload, safeExecute(rt, runFlags), runFlags.autoApprove)
	if err != nil {
		return emitError(rt, "dns-records delete", err)
	}
	return emitSuccess(rt, "dns-records delete", out, "", "", "", false)
}
