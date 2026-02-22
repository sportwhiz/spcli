# spcli Architecture

`main.go` boots into `cmd.Execute`.

The command dispatcher forwards to:

- `cmd` handlers (grouped by surface area)
- `internal/spaceship` API client (`Client` interface + `HTTPClient`)
- `internal/services` service abstraction and response orchestration
- `internal/app` runtime + credentials
- `internal/store` operation logs and idempotency support

Errors are normalized via `internal/errors` and emitted through `internal/output`.
