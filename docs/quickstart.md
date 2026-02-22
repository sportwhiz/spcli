# Quickstart

```bash
export SPACESHIP_API_KEY=...
export SPACESHIP_API_SECRET=...
./spcli init --api-base-url https://spaceship.dev --safety-require-apply true
./spcli domains available example.com --json
./spcli domains register example.com --payload '{"years":1}' --apply
./spcli async wait <operation-id> --timeout 2m --interval 3s
```
