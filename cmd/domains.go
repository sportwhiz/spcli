package cmd

import (
	"fmt"

	"github.com/sportwhiz/spcli/internal/app"
	"github.com/sportwhiz/spcli/internal/services"
)

func runDomains(rt *app.Runtime, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "domains help", map[string]any{
			"subcommands": []string{
				"list", "available", "available-bulk", "register", "renew", "restore",
				"transfer", "transfer-status", "transfer-auth-code", "auth-code", "auto-renew",
				"nameservers", "contacts", "delete", "email-protection", "privacy",
				"transfer-lock", "info", "get", "personal-nameservers",
			},
		}, "", "", "", false)
	}
	svc, err := serviceFromRuntime(rt)
	if err != nil {
		return emitError(rt, "domains", err)
	}

	switch args[0] {
	case "list":
		return runDomainsList(rt, svc, args[1:])
	case "available":
		return runDomainsAvailable(rt, svc, args[1:])
	case "available-bulk":
		return runDomainsAvailableBulk(rt, svc, args[1:])
	case "register":
		return runDomainsRegister(rt, svc, args[1:])
	case "renew":
		return runDomainsRenew(rt, svc, args[1:])
	case "restore":
		return runDomainsRestore(rt, svc, args[1:])
	case "transfer":
		return runDomainsTransfer(rt, svc, args[1:])
	case "transfer-status":
		return runDomainsTransferStatus(rt, svc, args[1:])
	case "transfer-auth-code":
		return runDomainsTransferAuthCode(rt, svc, args[1:])
	case "auth-code":
		return runDomainsAuthCode(rt, svc, args[1:])
	case "auto-renew":
		return runDomainsAutoRenew(rt, svc, args[1:])
	case "nameservers":
		return runDomainsNameservers(rt, svc, args[1:])
	case "contacts":
		return runDomainsContacts(rt, svc, args[1:])
	case "delete":
		return runDomainsDelete(rt, svc, args[1:])
	case "email-protection":
		return runDomainsEmailProtection(rt, svc, args[1:])
	case "privacy":
		return runDomainsPrivacy(rt, svc, args[1:])
	case "transfer-lock":
		return runDomainsTransferLock(rt, svc, args[1:])
	case "info":
		fallthrough
	case "get":
		return runDomainsInfo(rt, svc, args[1:])
	case "personal-nameservers":
		return runDomainsPersonalNameservers(rt, svc, args[1:])
	default:
		return emitError(rt, "domains", fmt.Errorf("unknown domains subcommand %q", args[0]))
	}
}

func runDomainsList(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, _ := parseFlags(args)
	take := parseIntFlag(flags, "take", 25)
	skip := parseIntFlag(flags, "skip", 0)
	out, err := svc.DomainsList(rt.Ctx, take, skip, flags["order-by"])
	if err != nil {
		return emitError(rt, "domains list", err)
	}
	return emitSuccess(rt, "domains list", out, "", "", "", false)
}

func runDomainsAvailable(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	_ = flags
	if err != nil {
		return emitError(rt, "domains available", err)
	}
	out, err := svc.DomainAvailable(rt.Ctx, domain)
	if err != nil {
		return emitError(rt, "domains available", err)
	}
	return emitSuccess(rt, "domains available", out, "", "", "", false)
}

func runDomainsAvailableBulk(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domains := positional
	if fromFlag := commaSeparated(flags["domains"]); len(fromFlag) > 0 {
		domains = fromFlag
	}
	if len(domains) == 0 {
		return emitError(rt, "domains available-bulk", fmt.Errorf("domains available-bulk requires at least one domain"))
	}
	out, err := svc.DomainAvailableBulk(rt.Ctx, domains)
	if err != nil {
		return emitError(rt, "domains available-bulk", err)
	}
	return emitSuccess(rt, "domains available-bulk", out, "", "", "", false)
}

func runDomainsRegister(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains register", err)
	}
	payload, _ := payloadFromArgs(flags)
	runFlags, _, _ := runtimeFlagsFromArgs(args)
	res, async, err := svc.DomainRegister(rt.Ctx, domain, payload, safeExecute(rt, runFlags), runFlags.autoApprove)
	if err != nil {
		return emitError(rt, "domains register", err)
	}
	return emitSuccess(rt, "domains register", res, async.AsyncID, async.AsyncStatus, async.AsyncType, async.AsyncWaited)
}

func runDomainsRenew(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains renew", err)
	}
	defaultYears := rt.Cfg.DefaultYears
	if defaultYears <= 0 {
		defaultYears = 1
	}
	payload := map[string]any{
		"years":                 parseIntFlag(flags, "years", defaultYears),
		"currentExpirationDate": flags["current-expiration-date"],
	}
	runFlags, _, _ := runtimeFlagsFromArgs(args)
	res, async, err := svc.DomainRenew(rt.Ctx, domain, payload, safeExecute(rt, runFlags), runFlags.autoApprove)
	if err != nil {
		return emitError(rt, "domains renew", err)
	}
	return emitSuccess(rt, "domains renew", res, async.AsyncID, async.AsyncStatus, async.AsyncType, async.AsyncWaited)
}

func runDomainsRestore(rt *app.Runtime, svc *services.Service, args []string) error {
	domain, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "domains restore", err)
	}
	runFlags, _, _ := runtimeFlagsFromArgs(args)
	res, async, err := svc.DomainRestore(rt.Ctx, domain, safeExecute(rt, runFlags), runFlags.autoApprove)
	if err != nil {
		return emitError(rt, "domains restore", err)
	}
	return emitSuccess(rt, "domains restore", res, async.AsyncID, async.AsyncStatus, async.AsyncType, async.AsyncWaited)
}

func runDomainsTransfer(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains transfer", err)
	}
	payload, _ := payloadFromArgs(flags)
	runFlags, _, _ := runtimeFlagsFromArgs(args)
	res, async, err := svc.DomainTransfer(rt.Ctx, domain, payload, safeExecute(rt, runFlags), runFlags.autoApprove)
	if err != nil {
		return emitError(rt, "domains transfer", err)
	}
	return emitSuccess(rt, "domains transfer", res, async.AsyncID, async.AsyncStatus, async.AsyncType, async.AsyncWaited)
}

func runDomainsTransferStatus(rt *app.Runtime, svc *services.Service, args []string) error {
	domain, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "domains transfer-status", err)
	}
	out, err := svc.DomainTransferStatus(rt.Ctx, domain)
	if err != nil {
		return emitError(rt, "domains transfer-status", err)
	}
	return emitSuccess(rt, "domains transfer-status", out, "", "", "", false)
}

func runDomainsTransferAuthCode(rt *app.Runtime, svc *services.Service, args []string) error {
	domain, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "domains transfer-auth-code", err)
	}
	out, err := svc.DomainTransferAuthCode(rt.Ctx, domain)
	if err != nil {
		return emitError(rt, "domains transfer-auth-code", err)
	}
	return emitSuccess(rt, "domains transfer-auth-code", out, "", "", "", false)
}

func runDomainsAuthCode(rt *app.Runtime, svc *services.Service, args []string) error {
	domain, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "domains auth-code", err)
	}
	out, err := svc.DomainAuthCode(rt.Ctx, domain)
	if err != nil {
		return emitError(rt, "domains auth-code", err)
	}
	return emitSuccess(rt, "domains auth-code", out, "", "", "", false)
}

func runDomainsAutoRenew(rt *app.Runtime, svc *services.Service, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "domains auto-renew", map[string]any{
			"subcommands": []string{"get", "update"},
		}, "", "", "", false)
	}
	action := args[0]
	switch action {
	case "get":
		domain, err := mustHaveArg(args[1:], 0)
		if err != nil {
			return emitError(rt, "domains auto-renew get", err)
		}
		out, err := svc.DomainAutoRenewGet(rt.Ctx, domain)
		if err != nil {
			return emitError(rt, "domains auto-renew get", err)
		}
		return emitSuccess(rt, "domains auto-renew get", out, "", "", "", false)
	case "update":
		flags, positional := parseFlags(args[1:])
		domain, err := mustHaveArg(positional, 0)
		if err != nil {
			return emitError(rt, "domains auto-renew update", err)
		}
		payload, err := requirePayload(flags)
		if err != nil {
			return emitError(rt, "domains auto-renew update", err)
		}
		runFlags, _, _ := runtimeFlagsFromArgs(args)
		out, async, err := svc.DomainAutoRenewUpdate(rt.Ctx, domain, payload, safeExecute(rt, runFlags), runFlags.autoApprove)
		if err != nil {
			return emitError(rt, "domains auto-renew update", err)
		}
		return emitSuccess(rt, "domains auto-renew update", out, async.AsyncID, async.AsyncStatus, async.AsyncType, async.AsyncWaited)
	default:
		return emitError(rt, "domains auto-renew", fmt.Errorf("unknown auto-renew subcommand %q", action))
	}
}

func runDomainsNameservers(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains nameservers", err)
	}
	var payload any
	if _, ok := flags["payload"]; ok {
		payload, err = payloadFromArgs(flags)
		if err != nil {
			return emitError(rt, "domains nameservers", err)
		}
	}
	out, err := svc.DomainNameservers(rt.Ctx, domain, payload)
	if err != nil {
		return emitError(rt, "domains nameservers", err)
	}
	return emitSuccess(rt, "domains nameservers", out, "", "", "", false)
}

func runDomainsContacts(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains contacts", err)
	}
	var payload any
	if _, ok := flags["payload"]; ok {
		payload, err = payloadFromArgs(flags)
		if err != nil {
			return emitError(rt, "domains contacts", err)
		}
	}
	out, err := svc.DomainContacts(rt.Ctx, domain, payload)
	if err != nil {
		return emitError(rt, "domains contacts", err)
	}
	return emitSuccess(rt, "domains contacts", out, "", "", "", false)
}

func runDomainsDelete(rt *app.Runtime, svc *services.Service, args []string) error {
	domain, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "domains delete", err)
	}
	runFlags, _, _ := runtimeFlagsFromArgs(args)
	out, async, err := svc.DomainDelete(rt.Ctx, domain, safeExecute(rt, runFlags), runFlags.autoApprove)
	if err != nil {
		return emitError(rt, "domains delete", err)
	}
	return emitSuccess(rt, "domains delete", out, async.AsyncID, async.AsyncStatus, async.AsyncType, async.AsyncWaited)
}

func runDomainsEmailProtection(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains email-protection", err)
	}
	var payload any
	if _, ok := flags["payload"]; ok {
		payload, err = payloadFromArgs(flags)
		if err != nil {
			return emitError(rt, "domains email-protection", err)
		}
	}
	out, err := svc.DomainEmailProtection(rt.Ctx, domain, payload)
	if err != nil {
		return emitError(rt, "domains email-protection", err)
	}
	return emitSuccess(rt, "domains email-protection", out, "", "", "", false)
}

func runDomainsPrivacy(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains privacy", err)
	}
	var payload any
	if _, ok := flags["payload"]; ok {
		payload, err = payloadFromArgs(flags)
		if err != nil {
			return emitError(rt, "domains privacy", err)
		}
	}
	out, err := svc.DomainPrivacyPreference(rt.Ctx, domain, payload)
	if err != nil {
		return emitError(rt, "domains privacy", err)
	}
	return emitSuccess(rt, "domains privacy", out, "", "", "", false)
}

func runDomainsTransferLock(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, positional := parseFlags(args)
	domain, err := mustHaveArg(positional, 0)
	if err != nil {
		return emitError(rt, "domains transfer-lock", err)
	}
	var payload any
	if _, ok := flags["payload"]; ok {
		payload, err = payloadFromArgs(flags)
		if err != nil {
			return emitError(rt, "domains transfer-lock", err)
		}
	}
	out, err := svc.DomainTransferLock(rt.Ctx, domain, payload)
	if err != nil {
		return emitError(rt, "domains transfer-lock", err)
	}
	return emitSuccess(rt, "domains transfer-lock", out, "", "", "", false)
}

func runDomainsInfo(rt *app.Runtime, svc *services.Service, args []string) error {
	domain, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "domains info", err)
	}
	out, err := svc.DomainInfo(rt.Ctx, domain)
	if err != nil {
		return emitError(rt, "domains info", err)
	}
	return emitSuccess(rt, "domains info", out, "", "", "", false)
}

func runDomainsPersonalNameservers(rt *app.Runtime, svc *services.Service, args []string) error {
	if len(args) < 2 {
		return emitError(rt, "domains personal-nameservers", fmt.Errorf("requires action and domain"))
	}
	action := args[0]
	domain := args[1]
	rest := args[2:]
	switch action {
	case "list":
		out, err := svc.DomainPersonalNameserversList(rt.Ctx, domain)
		if err != nil {
			return emitError(rt, "domains personal-nameservers list", err)
		}
		return emitSuccess(rt, "domains personal-nameservers list", out, "", "", "", false)
	case "get":
		host, err := mustHaveArg(rest, 0)
		if err != nil {
			return emitError(rt, "domains personal-nameservers get", err)
		}
		out, err := svc.DomainPersonalNameserverGet(rt.Ctx, domain, host)
		if err != nil {
			return emitError(rt, "domains personal-nameservers get", err)
		}
		return emitSuccess(rt, "domains personal-nameservers get", out, "", "", "", false)
	case "put":
		host, err := mustHaveArg(rest, 0)
		if err != nil {
			return emitError(rt, "domains personal-nameservers put", err)
		}
		flags, _ := parseFlags(rest[1:])
		payload, err := requirePayload(flags)
		if err != nil {
			return emitError(rt, "domains personal-nameservers put", err)
		}
		out, err := svc.DomainPersonalNameserverPut(rt.Ctx, domain, host, payload)
		if err != nil {
			return emitError(rt, "domains personal-nameservers put", err)
		}
		return emitSuccess(rt, "domains personal-nameservers put", out, "", "", "", false)
	case "delete":
		host, err := mustHaveArg(rest, 0)
		if err != nil {
			return emitError(rt, "domains personal-nameservers delete", err)
		}
		out, err := svc.DomainPersonalNameserverDelete(rt.Ctx, domain, host)
		if err != nil {
			return emitError(rt, "domains personal-nameservers delete", err)
		}
		return emitSuccess(rt, "domains personal-nameservers delete", out, "", "", "", false)
	default:
		return emitError(rt, "domains personal-nameservers", fmt.Errorf("unknown action %q", action))
	}
}

func safeExecute(rt *app.Runtime, flags runtimeFlags) bool {
	if !rt.Cfg.SafetyRequireApply {
		return true
	}
	return flags.apply || flags.autoApprove
}
