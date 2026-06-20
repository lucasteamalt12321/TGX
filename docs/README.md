# TGX Architecture

## Overview

TGX (Telegram Gateway eXtended) is a terminal-first Telegram client and automation gateway.

## System Architecture

```
User/Script/AI-Agent
       │
       ▼
   TGX CLI
       │
       ▼
   TGX Core
       │
   ┌───┼───┐
   ▼   ▼   ▼
Auth Chat Msg
   │   │   │
   ▼   ▼   ▼
Telegram API (MTProto)
```

## Modules

| Module | Purpose |
|--------|---------|
| telegram | Client interface and mock implementation |
| chats | Chat listing and management |
| messages | Message reading and sending |
| cache | SQLite local storage |
| config | YAML configuration |

## Data Flow

1. CLI parses command
2. Creates client (mock for now)
3. Connects to Telegram
4. Performs operation
5. Outputs result (text or JSON)

## Configuration

Config file: `~/.tgx/config.yaml`

Key settings:
- `mode`: normal/managed
- `cache.enabled`: Enable SQLite caching
- `cache.path`: Path to cache database
- `notifications.enabled`: Enable notifications

## Future Architecture

Phase 2-5 will add:
- Real MTProto client (gotd/td)
- MCP server for AI agents
- TUI interface (Bubble Tea)
- Media handling
- Search functionality
