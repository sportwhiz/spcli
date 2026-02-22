# spcli

Unofficial CLI of Spaceship

Spaceship CLI for domain workflows, built with Go.

## Requirements

- Go 1.25+
- Spaceship API credentials:
  - `SPACESHIP_API_KEY`
  - `SPACESHIP_API_SECRET`

## Build

```bash
GOOS=linux GOARCH=amd64 go build -o spcli .
```

## Run

```bash
export SPACESHIP_API_KEY=...
export SPACESHIP_API_SECRET=...
./spcli init --api-base-url https://spaceship.dev
./spcli domains available example.com
./spcli domains register example.com --apply
./spcli async wait <operation-id> --timeout 2m --interval 3s
```

## Docs

- [Commands](docs/commands.md)
- [Config](docs/config.md)
- [Output](docs/output.md)
- [Quickstart](docs/quickstart.md)
- [Architecture](docs/architecture.md)
