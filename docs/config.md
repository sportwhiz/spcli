# spcli Configuration

Config file: `~/.spcli/config.json`

## Fields

- `api_base_url` – default `https://spaceship.dev`
- `output_default` – JSON mode default (`json` or `ndjson`)
- `safety_require_apply` – require `--apply` for financial ops
- `timeout_seconds` – request timeout in seconds
- `retry_attempts` – number of retry attempts
- `retry_delay_ms` – base delay between retries
- `default_years` – default years for renew operations

## Environment Variables

- `SPACESHIP_API_KEY`
- `SPACESHIP_API_SECRET`
- `SPACESHIP_API_BASE_URL`
- `SPACESHIP_OUTPUT`
- `SPACESHIP_SAFETY_REQUIRE_APPLY`
- `SPACESHIP_TIMEOUT_SECONDS`
- `SPACESHIP_RETRY_ATTEMPTS`
- `SPACESHIP_RETRY_DELAY_MS`

`run-time env values` override values stored in `config.json`.
