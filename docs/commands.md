# spcli Commands

## Global

- `--json`, `--ndjson`, `--quiet`

## Core commands

- `spcli init`
- `spcli domains`:
  - `list`
  - `available`
  - `available-bulk`
  - `register`
  - `renew`
  - `restore`
  - `transfer`
  - `transfer-status`
  - `transfer-auth-code`
  - `auth-code`
  - `auto-renew [get|update]`
  - `nameservers`
  - `contacts`
  - `delete`
  - `email-protection`
  - `privacy`
  - `transfer-lock`
  - `info` / `get`
  - `personal-nameservers [list|get|put|delete]`
- `spcli contacts`:
  - `save`
  - `get`
  - `attributes [save|get]`
- `spcli dns-records`:
  - `list`
  - `save`
  - `delete`
- `spcli sellerhub`:
  - `checkout-link`
  - `domains [list|get|create|update|delete]`
  - `verification-records`
- `spcli async`:
  - `get`
  - `wait`
  - `watch`
