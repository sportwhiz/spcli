# spcli Output Envelope

Every command returns envelope JSON:

- `command`
- `timestamp_utc`
- `request_id`
- `result`
- `error`

Async commands additionally include:

- `async_operation_id`
- `async_status`
- `async_type`
- `waited`

NDJSON mode can be enabled with `--ndjson`; each record shares the same envelope shape.
