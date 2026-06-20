# TGX — Telegram Gateway eXtended

Terminal-first Telegram client and automation gateway.

## Features (Phase 1 - Core)

- CLI interface for Telegram
- Login/Logout
- List chats
- Read messages
- Send messages
- JSON output mode (`--json`)

## Installation

```bash
go build -o tgx ./cmd/tgx
```

## Usage

```bash
# Show version
tgx version

# Login (with phone number)
tgx login +1234567890

# Show current user
tgx me

# List chats
tgx chats
tgx chats --json

# Show messages
tgx messages CHAT_ID

# Send message
tgx send CHAT_ID "Hello World"
```

## Configuration

Config file: `~/.tgx/config.yaml`

```yaml
mode: normal

cache:
  enabled: true
  path: ~/.tgx/cache.db

notifications:
  enabled: true
```

## Architecture

```
TGX Core
├── telegram/    # Telegram client interface
├── chats/       # Chat management
├── messages/    # Message operations
├── cache/       # SQLite caching
└── config/      # YAML configuration
```

## Development

```bash
# Run tests
go test ./...

# Build
make build
```

## Roadmap

- [ ] Phase 1: Core CLI (current)
- [ ] Phase 2: Automation (wait/ask/assert)
- [ ] Phase 3: MCP Server
- [ ] Phase 4: TUI Client
- [ ] Phase 5: Advanced (media/search)
