package cmd

import (
	"fmt"

	"github.com/sportwhiz/spcli/internal/app"
	"github.com/sportwhiz/spcli/internal/services"
)

func runSellerHub(rt *app.Runtime, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "sellerhub help", map[string]any{
			"subcommands": []string{"checkout-link", "domains", "verification-records"},
		}, "", "", "", false)
	}
	svc, err := serviceFromRuntime(rt)
	if err != nil {
		return emitError(rt, "sellerhub", err)
	}
	switch args[0] {
	case "checkout-link":
		return runSellerHubCheckout(rt, svc, args[1:])
	case "domains":
		return runSellerHubDomains(rt, svc, args[1:])
	case "verification-records":
		out, err := svc.SellerHubVerificationRecords(rt.Ctx)
		if err != nil {
			return emitError(rt, "sellerhub verification-records", err)
		}
		return emitSuccess(rt, "sellerhub verification-records", out, "", "", "", false)
	default:
		return emitError(rt, "sellerhub", fmt.Errorf("unknown sellerhub subcommand %q", args[0]))
	}
}

func runSellerHubCheckout(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, _ := parseFlags(args)
	payload, err := requirePayload(flags)
	if err != nil {
		return emitError(rt, "sellerhub checkout-link", err)
	}
	out, err := svc.SellerHubCheckoutLink(rt.Ctx, payload)
	if err != nil {
		return emitError(rt, "sellerhub checkout-link", err)
	}
	return emitSuccess(rt, "sellerhub checkout-link", out, "", "", "", false)
}

func runSellerHubDomains(rt *app.Runtime, svc *services.Service, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "sellerhub domains", map[string]any{
			"subcommands": []string{"list", "get", "create", "update", "delete"},
		}, "", "", "", false)
	}
	switch args[0] {
	case "list":
		flags, _ := parseFlags(args[1:])
		take := parseIntFlag(flags, "take", 25)
		skip := parseIntFlag(flags, "skip", 0)
		out, err := svc.SellerHubDomainsList(rt.Ctx, take, skip)
		if err != nil {
			return emitError(rt, "sellerhub domains list", err)
		}
		return emitSuccess(rt, "sellerhub domains list", out, "", "", "", false)
	case "get":
		domain, err := mustHaveArg(args[1:], 0)
		if err != nil {
			return emitError(rt, "sellerhub domains get", err)
		}
		out, err := svc.SellerHubDomainGet(rt.Ctx, domain)
		if err != nil {
			return emitError(rt, "sellerhub domains get", err)
		}
		return emitSuccess(rt, "sellerhub domains get", out, "", "", "", false)
	case "create":
		flags, _ := parseFlags(args[1:])
		payload, err := requirePayload(flags)
		if err != nil {
			return emitError(rt, "sellerhub domains create", err)
		}
		runFlags, _, _ := runtimeFlagsFromArgs(args)
		out, err := svc.SellerHubDomainCreate(rt.Ctx, payload, safeExecute(rt, runFlags), runFlags.autoApprove)
		if err != nil {
			return emitError(rt, "sellerhub domains create", err)
		}
		return emitSuccess(rt, "sellerhub domains create", out, "", "", "", false)
	case "update":
		if len(args) < 2 {
			return emitError(rt, "sellerhub domains update", fmt.Errorf("sellerhub domains update requires domain"))
		}
		flags, _ := parseFlags(args[2:])
		payload, err := requirePayload(flags)
		if err != nil {
			return emitError(rt, "sellerhub domains update", err)
		}
		runFlags, _, _ := runtimeFlagsFromArgs(args)
		out, err := svc.SellerHubDomainUpdate(rt.Ctx, args[1], payload, safeExecute(rt, runFlags), runFlags.autoApprove)
		if err != nil {
			return emitError(rt, "sellerhub domains update", err)
		}
		return emitSuccess(rt, "sellerhub domains update", out, "", "", "", false)
	case "delete":
		domain, err := mustHaveArg(args[1:], 0)
		if err != nil {
			return emitError(rt, "sellerhub domains delete", err)
		}
		runFlags, _, _ := runtimeFlagsFromArgs(args)
		out, err := svc.SellerHubDomainDelete(rt.Ctx, domain, safeExecute(rt, runFlags), runFlags.autoApprove)
		if err != nil {
			return emitError(rt, "sellerhub domains delete", err)
		}
		return emitSuccess(rt, "sellerhub domains delete", out, "", "", "", false)
	default:
		return emitError(rt, "sellerhub domains", fmt.Errorf("unknown sellerhub domains subcommand %q", args[0]))
	}
}
