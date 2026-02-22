package cmd

import (
	"fmt"

	"github.com/sportwhiz/spcli/internal/app"
	"github.com/sportwhiz/spcli/internal/services"
)

func runContacts(rt *app.Runtime, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "contacts help", map[string]any{
			"subcommands": []string{"save", "get", "attributes", "attributes get"},
		}, "", "", "", false)
	}
	svc, err := serviceFromRuntime(rt)
	if err != nil {
		return emitError(rt, "contacts", err)
	}

	switch args[0] {
	case "save":
		return runContactsSave(rt, svc, args[1:])
	case "get":
		return runContactsGet(rt, svc, args[1:])
	case "attributes":
		return runContactAttributes(rt, svc, args[1:])
	default:
		return emitError(rt, "contacts", fmt.Errorf("unknown contacts subcommand %q", args[0]))
	}
}

func runContactsSave(rt *app.Runtime, svc *services.Service, args []string) error {
	flags, _ := parseFlags(args)
	payload, err := requirePayload(flags)
	if err != nil {
		return emitError(rt, "contacts save", err)
	}
	out, err := svc.ContactSave(rt.Ctx, payload)
	if err != nil {
		return emitError(rt, "contacts save", err)
	}
	return emitSuccess(rt, "contacts save", out, "", "", "", false)
}

func runContactsGet(rt *app.Runtime, svc *services.Service, args []string) error {
	id, err := mustHaveArg(args, 0)
	if err != nil {
		return emitError(rt, "contacts get", err)
	}
	out, err := svc.ContactGet(rt.Ctx, id)
	if err != nil {
		return emitError(rt, "contacts get", err)
	}
	return emitSuccess(rt, "contacts get", out, "", "", "", false)
}

func runContactAttributes(rt *app.Runtime, svc *services.Service, args []string) error {
	if len(args) == 0 || isHelpToken(args[0]) {
		return emitSuccess(rt, "contacts attributes", map[string]any{
			"subcommands": []string{"save", "get"},
		}, "", "", "", false)
	}
	switch args[0] {
	case "save":
		flags, _ := parseFlags(args[1:])
		payload, err := requirePayload(flags)
		if err != nil {
			return emitError(rt, "contacts attributes save", err)
		}
		out, err := svc.ContactAttributeSave(rt.Ctx, payload)
		if err != nil {
			return emitError(rt, "contacts attributes save", err)
		}
		return emitSuccess(rt, "contacts attributes save", out, "", "", "", false)
	case "get":
		id, err := mustHaveArg(args[1:], 0)
		if err != nil {
			return emitError(rt, "contacts attributes get", err)
		}
		out, err := svc.ContactAttributeGet(rt.Ctx, id)
		if err != nil {
			return emitError(rt, "contacts attributes get", err)
		}
		return emitSuccess(rt, "contacts attributes get", out, "", "", "", false)
	default:
		return emitError(rt, "contacts attributes", fmt.Errorf("unknown subcommand %q", args[0]))
	}
}
